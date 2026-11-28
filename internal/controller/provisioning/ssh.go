// Package provisioning stores controller-local provisioning inputs, never infrastructure.
package provisioning

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sync"

	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
)

var (
	ErrInvalid  = errors.New("invalid provisioning input")
	ErrConflict = errors.New("managed provisioning record already exists or trust binding conflicts")
	ErrNotFound = errors.New("managed provisioning record not found")
	validName   = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,62}$`)
)

func ValidName(name string) bool { return validName.MatchString(name) }

type Identity struct{ Name, PublicKey, PrivateKeyFile string }
type Access struct {
	ID, VMName, IdentityName, PublicKey, PrivateKeyFile, KnownHostsFile, State string
	VMIdentity, IP, KeyFingerprint                                             string
	ReviewedVMIdentity, ReviewedIP, ReviewedKeyFingerprint, ReviewedKnownHosts string
	// Recorded before file publication, so interrupted publication can only recover this exact binding.
	KnownHosts string `json:"knownHosts,omitempty"`
}
type Trust struct{ VMIdentity, IP, KeyFingerprint, KnownHosts string }
type Store struct {
	root string
	mu   sync.Mutex
}

func NewStore(root string) *Store { return &Store{root: root} }

func (s *Store) identity(name string) (*Identity, error) {
	if !ValidName(name) {
		return nil, ErrInvalid
	}
	var i Identity
	if err := readRecord(s.root, filepath.Join(s.root, "ssh", "identities", name, "record.json"), &i); err != nil {
		return nil, err
	}
	if i.Name != name || i.PrivateKeyFile != filepath.Join(s.root, "ssh", "identities", name, "id_ed25519") {
		return nil, ErrConflict
	}
	return &i, nil
}
func (s *Store) CreateIdentity(ctx context.Context, name string) (*Identity, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !ValidName(name) {
		return nil, ErrInvalid
	}
	base := filepath.Join(s.root, "ssh", "identities")
	if err := privateDir(s.root, filepath.Join(s.root, "ssh")); err != nil {
		return nil, err
	}
	if err := privateDir(s.root, base); err != nil {
		return nil, err
	}
	dir := filepath.Join(base, name)
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	block, err := ssh.MarshalPrivateKey(private, "")
	if err != nil {
		return nil, err
	}
	key, err := ssh.NewPublicKey(public)
	if err != nil {
		return nil, err
	}
	i := &Identity{Name: name, PublicKey: string(ssh.MarshalAuthorizedKey(key)), PrivateKeyFile: filepath.Join(dir, "id_ed25519")}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := makePrivateDir(s.root, dir); err != nil {
		return nil, err
	}
	if err := exclusive(s.root, i.PrivateKeyFile, pem.EncodeToMemory(block)); err != nil {
		return nil, err
	}
	if err := exclusive(s.root, i.PrivateKeyFile+".pub", []byte(i.PublicKey)); err != nil {
		return nil, err
	}
	if err := writeRecord(s.root, filepath.Join(dir, "record.json"), i, false); err != nil {
		return nil, err
	}
	return i, syncDir(s.root, base)
}
func (s *Store) ListIdentities() ([]*Identity, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entries, err := privateEntries(s.root, filepath.Join(s.root, "ssh", "identities"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]*Identity, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			return nil, ErrConflict
		}
		i, err := s.identity(entry.Name())
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, nil
}
func (s *Store) CreateAccess(ctx context.Context, identityName, vmName string) (*Access, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !ValidName(vmName) {
		return nil, ErrInvalid
	}
	i, err := s.identity(identityName)
	if err != nil {
		return nil, err
	}
	base := filepath.Join(s.root, "ssh", "access")
	if err := privateDir(s.root, base); err != nil {
		return nil, err
	}
	id := uuid.NewString()
	dir := filepath.Join(base, id)
	if err := makePrivateDir(s.root, dir); err != nil {
		return nil, err
	}
	a := &Access{ID: id, VMName: vmName, IdentityName: i.Name, PublicKey: i.PublicKey, PrivateKeyFile: i.PrivateKeyFile, KnownHostsFile: filepath.Join(dir, "known_hosts"), State: "unverified"}
	if err := writeRecord(s.root, filepath.Join(dir, "record.json"), a, false); err != nil {
		return nil, err
	}
	return a, syncDir(s.root, base)
}
func (s *Store) access(id string) (*Access, error) {
	parsed, err := uuid.Parse(id)
	if err != nil || parsed.String() != id {
		return nil, ErrInvalid
	}
	var a Access
	if err := readRecord(s.root, filepath.Join(s.root, "ssh", "access", id, "record.json"), &a); err != nil {
		return nil, err
	}
	if a.ID != id || a.KnownHostsFile != filepath.Join(s.root, "ssh", "access", id, "known_hosts") || !ValidName(a.VMName) {
		return nil, ErrConflict
	}
	return &a, nil
}
func (s *Store) ListAccess(vmName string) ([]*Access, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entries, err := privateEntries(s.root, filepath.Join(s.root, "ssh", "access"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]*Access, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			return nil, ErrConflict
		}
		a, err := s.access(entry.Name())
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if vmName == "" || a.VMName == vmName {
			out = append(out, a)
		}
	}
	return out, nil
}

// Review records only an inspection candidate, never an accepted SSH trust file.
func (s *Store) Review(ctx context.Context, id string, inspect func(string) (*Trust, error)) (*Access, *Trust, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	a, err := s.access(id)
	if err != nil {
		return nil, nil, err
	}
	trust, err := inspect(a.VMName)
	if err != nil {
		return nil, nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if trust == nil || trust.VMIdentity == "" || trust.IP == "" || trust.KeyFingerprint == "" || trust.KnownHosts == "" {
		return nil, nil, ErrConflict
	}
	if a.State != "unverified" {
		if a.VMIdentity != trust.VMIdentity || a.IP != trust.IP || a.KeyFingerprint != trust.KeyFingerprint || a.KnownHosts != trust.KnownHosts {
			return nil, nil, ErrConflict
		}
	} else {
		a.ReviewedVMIdentity = trust.VMIdentity
		a.ReviewedIP = trust.IP
		a.ReviewedKeyFingerprint = trust.KeyFingerprint
		a.ReviewedKnownHosts = trust.KnownHosts
		if err := writeRecord(s.root, filepath.Join(s.root, "ssh", "access", id, "record.json"), a, true); err != nil {
			return nil, nil, err
		}
	}
	return a, trust, nil
}

// Verify re-inspects under the same serialization boundary as trust publication.
// The caller must present the exact reviewed identity, IP and fingerprint.
func (s *Store) Verify(ctx context.Context, id, expectedIdentity, expectedIP, expectedFingerprint string, inspect func(string) (*Trust, error)) (*Access, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if expectedIdentity == "" || expectedIP == "" || expectedFingerprint == "" {
		return nil, ErrInvalid
	}
	a, err := s.access(id)
	if err != nil {
		return nil, err
	}
	trust, err := inspect(a.VMName)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if trust == nil || trust.VMIdentity != expectedIdentity || trust.IP != expectedIP || trust.KeyFingerprint != expectedFingerprint || trust.KnownHosts == "" {
		return nil, ErrConflict
	}
	record := filepath.Join(s.root, "ssh", "access", id, "record.json")
	recoverable := a.State == "publishing" || a.State == "verified"
	if recoverable {
		if a.VMIdentity != trust.VMIdentity || a.IP != trust.IP || a.KeyFingerprint != trust.KeyFingerprint || a.KnownHosts != trust.KnownHosts {
			return nil, ErrConflict
		}
	} else {
		if a.State != "unverified" {
			return nil, ErrConflict
		}
		if a.ReviewedVMIdentity != trust.VMIdentity || a.ReviewedIP != trust.IP || a.ReviewedKeyFingerprint != trust.KeyFingerprint || a.ReviewedKnownHosts != trust.KnownHosts {
			return nil, ErrConflict
		}
		// No unrecorded file can become trust, even if it happens to match fresh inspection.
		if _, err := os.Lstat(a.KnownHostsFile); !os.IsNotExist(err) {
			if err != nil {
				return nil, err
			}
			return nil, ErrConflict
		}
		a.State = "publishing"
		a.VMIdentity = trust.VMIdentity
		a.IP = trust.IP
		a.KeyFingerprint = trust.KeyFingerprint
		a.KnownHosts = trust.KnownHosts
		if err := writeRecord(s.root, record, a, true); err != nil {
			return nil, err
		}
	}
	// Write privately and completely, then publish with a no-overwrite hard link.
	// A crash can leave an unlinked temp file, never a partially written trusted file.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := publishTrust(s.root, a.KnownHostsFile, []byte(a.KnownHosts), recoverable); err != nil {
		return nil, err
	}
	a.State = "verified"
	if err := writeRecord(s.root, record, a, true); err != nil {
		return nil, err
	}
	return a, nil
}
