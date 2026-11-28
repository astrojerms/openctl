package provisioning

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func seedConfig(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	data := `customExtension:
  retained: true
providers:
  proxmox:
    default-context: original
    defaults:
      storage: local-lvm
    contexts:
      original:
        endpoint: https://original.example.test
        credentials: shared
        customPlacement: retain
      sibling:
        endpoint: https://sibling.example.test
        credentials: shared
    credentials:
      shared:
        tokenId: fixture@pve!original
        tokenSecret: keep-private
  other:
    command: keep-plugin
controller:
  address: keep-controller
`
	if err := os.WriteFile(filepath.Join(root, "config.yaml"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return root
}
func TestNamedContextSavePreservesOtherContextsCredentialsAndExtensions(t *testing.T) {
	root := seedConfig(t)
	doc, err := ReadConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.SaveContext(root, ContextInput{Name: "original", Endpoint: "https://edited.example.test", TokenID: "fixture@pve!edited"}); err != nil {
		t.Fatal(err)
	}
	saved, err := ReadConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	p := saved.Config().Providers["proxmox"]
	if len(p.Contexts) != 2 || p.DefaultContext != "original" || p.Contexts["sibling"].Endpoint != "https://sibling.example.test" || p.Defaults["storage"] != "local-lvm" {
		t.Fatal("other context or defaults changed")
	}
	if p.Credentials["shared"].TokenID != "fixture@pve!original" || p.Credentials["shared"].TokenSecret != "keep-private" {
		t.Fatal("shared credential mutated")
	}
	edited := p.Credentials[p.Contexts["original"].Credentials]
	if edited.TokenID != "fixture@pve!edited" || edited.TokenSecret != "keep-private" {
		t.Fatal("empty secret did not preserve detached credential")
	}
	data, err := os.ReadFile(filepath.Join(root, "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	if raw["customExtension"] == nil || !strings.Contains(string(data), "customPlacement: retain") || !strings.Contains(string(data), "keep-plugin") || !strings.Contains(string(data), "keep-controller") {
		t.Fatal("unknown config settings were lost")
	}
	if err := saved.SaveContext(root, ContextInput{Name: "second", Endpoint: "https://second.example.test", TokenID: "fixture", TokenSecret: "new", SetDefault: true}); err != nil {
		t.Fatal(err)
	}
	saved, err = ReadConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	if p := saved.Config().Providers["proxmox"]; len(p.Contexts) != 3 || p.DefaultContext != "second" {
		t.Fatal("new named save lost existing contexts or explicit default")
	}
	info, err := os.Stat(filepath.Join(root, "config.yaml"))
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("config permissions", err)
	}
}
func caFixture(t *testing.T) string {
	t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "fixture CA"}, NotBefore: time.Unix(0, 0), NotAfter: time.Unix(4102444800, 0), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	der, err := x509.CreateCertificate(rand.Reader, template, template, public, private)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}
func TestPublicBootstrapInputsPublishPrivatelyWithoutYAMLEditing(t *testing.T) {
	root := seedConfig(t)
	s := NewStore(root)
	identity, err := s.CreateIdentity(context.Background(), "bootstrap")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := ReadConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	hosts := "pve.example.test " + identity.PublicKey
	input := ContextInput{Name: "lab", Endpoint: "https://pve.example.test:8006", TokenID: "fixture", TokenSecret: "private", CAPEM: caFixture(t), KnownHosts: hosts, SnippetSSH: &SnippetSSH{Hosts: map[string]string{"pve": "pve.example.test"}, User: "root", IdentityFile: identity.PrivateKeyFile}}
	if err := doc.SaveContext(root, input); err != nil {
		t.Fatal(err)
	}
	saved, err := ReadConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	c := saved.Config().Providers["proxmox"].Contexts["lab"]
	for path, want := range map[string]string{c.CAFile: input.CAPEM, c.SnippetSSH.KnownHostsFile: hosts} {
		data, err := os.ReadFile(path)
		if err != nil || string(data) != want {
			t.Fatal("public trust publication", err)
		}
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("public trust mode", err)
		}
	}
	if c.InsecureSkipVerify || c.SnippetSSH.IdentityFile != identity.PrivateKeyFile || c.SnippetSSH.Hosts["pve"] != "pve.example.test" {
		t.Fatal("bootstrap config mismatch")
	}
}
func TestInvalidContextInputsPublishNothing(t *testing.T) {
	for _, kind := range []string{"http", "secret-sources", "ca-sources", "private-ca", "malformed-hosts", "ssh-host-injection", "identity-path"} {
		t.Run(kind, func(t *testing.T) {
			root := seedConfig(t)
			before, err := os.ReadFile(filepath.Join(root, "config.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			in := ContextInput{Name: "lab", Endpoint: "https://pve.example.test", TokenID: "fixture", TokenSecret: "new", CAPEM: caFixture(t)}
			switch kind {
			case "http":
				in.Endpoint = "http://pve.example.test"
			case "secret-sources":
				in.TokenSecretFile = "/not/read"
			case "ca-sources":
				in.CAFile = "/not/read"
			case "private-ca":
				in.CAPEM = "-----BEGIN PRIVATE KEY-----\nprivate\n-----END PRIVATE KEY-----"
			case "malformed-hosts":
				in.KnownHosts = "not a host key"
				in.SnippetSSH = &SnippetSSH{}
			case "ssh-host-injection":
				in.SnippetSSH = &SnippetSSH{Hosts: map[string]string{"pve": "-oProxyCommand=bad"}}
			case "identity-path":
				in.SnippetSSH = &SnippetSSH{IdentityFile: "/not/read"}
			}
			doc, err := ReadConfig(root)
			if err != nil {
				t.Fatal(err)
			}
			if err := doc.SaveContext(root, in); !errors.Is(err, ErrInvalid) {
				t.Fatal("unsafe input accepted", err)
			}
			after, err := os.ReadFile(filepath.Join(root, "config.yaml"))
			if err != nil || string(after) != string(before) {
				t.Fatal("invalid request changed config", err)
			}
			if _, err := os.Stat(filepath.Join(root, "provisioning")); !os.IsNotExist(err) {
				t.Fatal("invalid request published trust files", err)
			}
		})
	}
}

func TestInvalidNativeEndpointCannotBreakTheNextControllerStartup(t *testing.T) {
	for _, endpoint := range []string{"https://pve.example:99999", "https://pve.example:0", "https://pve.example:", "https://pve.example?", "https://pve.example#", "https://[not-an-ip]"} {
		t.Run(endpoint, func(t *testing.T) {
			root := seedConfig(t)
			before, err := os.ReadFile(filepath.Join(root, "config.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			doc, err := ReadConfig(root)
			if err != nil {
				t.Fatal(err)
			}
			if err := doc.SaveContext(root, ContextInput{Name: "new", Endpoint: endpoint, TokenID: "fixture", TokenSecret: "secret", CAPEM: caFixture(t)}); !errors.Is(err, ErrInvalid) {
				t.Fatal("persisted endpoint rejected by native startup", err)
			}
			after, err := os.ReadFile(filepath.Join(root, "config.yaml"))
			if err != nil || string(after) != string(before) {
				t.Fatal("invalid endpoint changed configuration", err)
			}
			if _, err := os.Stat(filepath.Join(root, "provisioning")); !os.IsNotExist(err) {
				t.Fatal("invalid endpoint published trust files", err)
			}
		})
	}
}
