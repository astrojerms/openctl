package provisioning

import (
	"bytes"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
	"gopkg.in/yaml.v3"

	"github.com/openctl/openctl/internal/config"
	proxmoxclient "github.com/openctl/openctl/pkg/proxmox/client"
)

type SnippetSSH struct {
	Hosts                              map[string]string
	User, IdentityFile, KnownHostsFile string
}
type ContextInput struct {
	Name, Endpoint, Node, TokenID, TokenSecret, TokenSecretFile, CAFile, CAPEM, KnownHosts string
	SnippetSSH                                                                             *SnippetSSH
	SetDefault                                                                             bool
}

// ConfigDocument edits the YAML tree rather than round-tripping only known fields.
// Other providers, credentials, extensions and controller settings survive a save.
type ConfigDocument struct {
	root   *yaml.Node
	cfg    *config.Config
	digest [32]byte
}

func ReadConfig(root string) (*ConfigDocument, error) {
	path := filepath.Join(root, config.ConfigFileName)
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	doc := &yaml.Node{}
	if len(data) != 0 {
		if err := yaml.Unmarshal(data, doc); err != nil {
			return nil, err
		}
	}
	if len(doc.Content) == 0 {
		doc = &yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}}
	}
	if doc.Content[0].Kind != yaml.MappingNode {
		return nil, ErrInvalid
	}
	cfg, err := config.LoadFromFile(path)
	if err != nil {
		return nil, err
	}
	return &ConfigDocument{root: doc, cfg: cfg, digest: sha256.Sum256(data)}, nil
}
func (d *ConfigDocument) Config() *config.Config { return d.cfg }
func (d *ConfigDocument) Digest() [32]byte       { return d.digest }
func mapValue(node *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}
func setValue(node *yaml.Node, key string, value any) error {
	next := &yaml.Node{}
	if err := next.Encode(value); err != nil {
		return err
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			node.Content[i+1] = next
			return nil
		}
	}
	node.Content = append(node.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, next)
	return nil
}
func mapping(node *yaml.Node, key string) (*yaml.Node, error) {
	if next := mapValue(node, key); next != nil {
		if next.Kind != yaml.MappingNode {
			return nil, ErrInvalid
		}
		return next, nil
	}
	next := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	node.Content = append(node.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, next)
	return next, nil
}
func publicCA(data []byte) error {
	count := 0
	for len(bytes.TrimSpace(data)) != 0 {
		data = bytes.TrimSpace(data)
		if !bytes.HasPrefix(data, []byte("-----BEGIN CERTIFICATE-----")) {
			return ErrInvalid
		}
		block, rest := pem.Decode(data)
		if block == nil || block.Type != "CERTIFICATE" {
			return ErrInvalid
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil || !cert.IsCA {
			return ErrInvalid
		}
		count++
		data = rest
	}
	if count == 0 {
		return ErrInvalid
	}
	return nil
}
func publicHosts(data []byte) error {
	count := 0
	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		_, hosts, key, _, rest, err := ssh.ParseKnownHosts([]byte(line))
		if err != nil || len(hosts) == 0 || key == nil || len(bytes.TrimSpace(rest)) != 0 {
			return ErrInvalid
		}
		count++
	}
	if count == 0 {
		return ErrInvalid
	}
	return nil
}
func readInput(path string) ([]byte, error) {
	expanded, err := config.ExpandPath(path)
	if err != nil {
		return nil, ErrInvalid
	}
	info, err := os.Stat(expanded)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1024*1024 {
		return nil, ErrInvalid
	}
	data, err := os.ReadFile(expanded)
	if err != nil {
		return nil, ErrInvalid
	}
	return data, nil
}
func safeHost(value string) bool {
	if value == "" || strings.HasPrefix(value, "-") {
		return false
	}
	for _, r := range value {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune(".-_:[]%", r) {
			continue
		}
		return false
	}
	return true
}

// SaveContext validates every supplied input before publishing any config or trust file.
func (d *ConfigDocument) SaveContext(root string, in ContextInput) error {
	if !ValidName(in.Name) || proxmoxclient.ValidateEndpoint(in.Endpoint) != nil {
		return ErrInvalid
	}
	if in.Node != "" && !ValidName(in.Node) || in.TokenID == "" || strings.ContainsAny(in.TokenID, "\r\n") || len(in.TokenSecret) > 65536 {
		return ErrInvalid
	}
	if in.TokenSecret != "" && in.TokenSecretFile != "" || in.CAFile != "" && in.CAPEM != "" {
		return ErrInvalid
	}
	if in.TokenSecretFile != "" {
		data, err := readInput(in.TokenSecretFile)
		if err != nil || strings.TrimSpace(string(data)) == "" {
			return ErrInvalid
		}
	}
	if len(in.CAPEM) > 1024*1024 || len(in.KnownHosts) > 1024*1024 {
		return ErrInvalid
	}
	if in.CAPEM != "" {
		if err := publicCA([]byte(in.CAPEM)); err != nil {
			return err
		}
	}
	if in.CAFile != "" {
		data, err := readInput(in.CAFile)
		if err != nil {
			return err
		}
		if err := publicCA(data); err != nil {
			return err
		}
	}
	if in.KnownHosts != "" {
		if err := publicHosts([]byte(in.KnownHosts)); err != nil {
			return err
		}
	}
	if in.SnippetSSH != nil {
		s := in.SnippetSSH
		if len(s.Hosts) > 256 || s.User != "" && !ValidName(s.User) || in.KnownHosts != "" && s.KnownHostsFile != "" {
			return ErrInvalid
		}
		if strings.ContainsAny(s.IdentityFile, "\x00\r\n") || strings.ContainsAny(s.KnownHostsFile, "\x00\r\n\"\\") {
			return ErrInvalid
		}
		for node, host := range s.Hosts {
			if !ValidName(node) || !safeHost(host) {
				return ErrInvalid
			}
		}
		if s.IdentityFile != "" {
			data, err := readInput(s.IdentityFile)
			if err != nil {
				return err
			}
			if _, err := ssh.ParsePrivateKey(data); err != nil {
				return ErrInvalid
			}
		}
		if s.KnownHostsFile != "" {
			data, err := readInput(s.KnownHostsFile)
			if err != nil {
				return err
			}
			if err := publicHosts(data); err != nil {
				return err
			}
		}
	} else if in.KnownHosts != "" {
		return ErrInvalid
	}
	providers, err := mapping(d.root.Content[0], "providers")
	if err != nil {
		return err
	}
	provider, err := mapping(providers, "proxmox")
	if err != nil {
		return err
	}
	contexts, err := mapping(provider, "contexts")
	if err != nil {
		return err
	}
	credentials, err := mapping(provider, "credentials")
	if err != nil {
		return err
	}
	// Detach this context from shared credentials before editing. Never mutate another context's token.
	cred := config.Credential{}
	existing := d.cfg.Providers["proxmox"]
	if existing != nil {
		if c := existing.Contexts[in.Name]; c != nil {
			if old := existing.Credentials[c.Credentials]; old != nil {
				cred = *old
			}
		}
	}
	cred.TokenID = in.TokenID
	if in.TokenSecret != "" {
		cred.TokenSecret = in.TokenSecret
		cred.TokenSecretFile = ""
	} else if in.TokenSecretFile != "" {
		cred.TokenSecret = ""
		cred.TokenSecretFile = in.TokenSecretFile
	}
	if cred.TokenSecret == "" && cred.TokenSecretFile == "" {
		return ErrInvalid
	}
	credName := "console-" + in.Name
	if existing != nil {
		for name, c := range existing.Contexts {
			if name != in.Name && c != nil && c.Credentials == credName {
				credName = "console-" + uuid.NewString()
				break
			}
		}
		if current := existing.Contexts[in.Name]; current == nil || current.Credentials != credName {
			if _, found := existing.Credentials[credName]; found {
				credName = "console-" + uuid.NewString()
			}
		}
	}
	contextNode, err := mapping(contexts, in.Name)
	if err != nil {
		return err
	}
	// Managed public trust files are immutable, unique publications. No existing trust is overwritten.
	managed := filepath.Join(root, "provisioning")
	if in.CAPEM != "" || in.KnownHosts != "" {
		if err := privateDir(root, managed); err != nil {
			return err
		}
	}
	if in.CAPEM != "" {
		in.CAFile = filepath.Join(managed, "ca-"+uuid.NewString()+".pem")
		if err := exclusive(root, in.CAFile, []byte(in.CAPEM)); err != nil {
			return err
		}
	}
	if in.KnownHosts != "" {
		in.SnippetSSH.KnownHostsFile = filepath.Join(managed, "hosts-"+uuid.NewString())
		if err := exclusive(root, in.SnippetSSH.KnownHostsFile, []byte(in.KnownHosts)); err != nil {
			return err
		}
	}
	for key, value := range map[string]any{"endpoint": in.Endpoint, "node": in.Node, "credentials": credName, "caFile": in.CAFile, "insecureSkipVerify": false} {
		if err := setValue(contextNode, key, value); err != nil {
			return err
		}
	}
	if in.SnippetSSH != nil {
		s := in.SnippetSSH
		if err := setValue(contextNode, "snippetSSH", map[string]any{"hosts": s.Hosts, "user": s.User, "identityFile": s.IdentityFile, "knownHostsFile": s.KnownHostsFile}); err != nil {
			return err
		}
	} else {
		if err := setValue(contextNode, "snippetSSH", nil); err != nil {
			return err
		}
	}
	if err := setValue(credentials, credName, cred); err != nil {
		return err
	}
	if in.SetDefault {
		if err := setValue(provider, "default-context", in.Name); err != nil {
			return err
		}
	}
	data, err := yaml.Marshal(d.root)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(root, ".config-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(data)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := os.Rename(f.Name(), filepath.Join(root, config.ConfigFileName)); err != nil {
		return err
	}
	return syncDir(root, root)
}
