package provisioning

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func preparedAccess(t *testing.T) (*Store, *Access) {
	t.Helper()
	root := t.TempDir()
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	s := NewStore(root)
	i, err := s.CreateIdentity(context.Background(), "controller")
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.CreateAccess(context.Background(), i.Name, "guest")
	if err != nil {
		t.Fatal(err)
	}
	return s, a
}
func trustFixture() *Trust {
	return &Trust{VMIdentity: "immutable-vm-1", IP: "192.0.2.10", KeyFingerprint: "SHA256:fixture", KnownHosts: "192.0.2.10 ssh-ed25519 fixture\n"}
}
func reviewFixture(t *testing.T, s *Store, a *Access, trust *Trust) {
	t.Helper()
	_, _, err := s.Review(context.Background(), a.ID, func(string) (*Trust, error) { return trust, nil })
	if err != nil {
		t.Fatal(err)
	}
}
func TestManagedIdentityAndIntentNeverPublishUnreviewedTrust(t *testing.T) {
	s, a := preparedAccess(t)
	if a.State != "unverified" || a.PublicKey == "" {
		t.Fatal("intent lacks stable identity")
	}
	if _, err := os.Stat(a.KnownHostsFile); !os.IsNotExist(err) {
		t.Fatal("unverified intent created trust", err)
	}
	for _, p := range []string{a.PrivateKeyFile, a.PrivateKeyFile + ".pub"} {
		info, err := os.Stat(p)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("unsafe key permissions", err)
		}
	}
	if _, err := s.CreateIdentity(context.Background(), "controller"); !errors.Is(err, ErrConflict) {
		t.Fatal("identity overwrite accepted", err)
	}
	if _, err := s.CreateIdentity(context.Background(), "../escape"); !errors.Is(err, ErrInvalid) {
		t.Fatal("unsafe identity name", err)
	}
	fresh := trustFixture()
	if _, err := s.Verify(context.Background(), a.ID, fresh.VMIdentity, fresh.IP, fresh.KeyFingerprint, func(string) (*Trust, error) { return fresh, nil }); !errors.Is(err, ErrConflict) {
		t.Fatal("verification without explicit review accepted", err)
	}
	reviewFixture(t, s, a, fresh)
	if _, err := os.Stat(a.KnownHostsFile); !os.IsNotExist(err) {
		t.Fatal("review created trust", err)
	}
}
func TestVerifyRequiresFreshIdentityIPAndKey(t *testing.T) {
	for _, change := range []string{"identity", "ip", "key", "content"} {
		t.Run(change, func(t *testing.T) {
			s, a := preparedAccess(t)
			reviewed := trustFixture()
			reviewFixture(t, s, a, reviewed)
			fresh := *reviewed
			switch change {
			case "identity":
				fresh.VMIdentity = "replacement"
			case "ip":
				fresh.IP = "192.0.2.11"
			case "key":
				fresh.KeyFingerprint = "changed"
			case "content":
				fresh.KnownHosts = "other"
			}
			if _, err := s.Verify(context.Background(), a.ID, reviewed.VMIdentity, reviewed.IP, reviewed.KeyFingerprint, func(string) (*Trust, error) { return &fresh, nil }); !errors.Is(err, ErrConflict) {
				t.Fatal("fresh inspection mismatch accepted", err)
			}
			if _, err := os.Stat(a.KnownHostsFile); !os.IsNotExist(err) {
				t.Fatal("mismatch published trust", err)
			}
		})
	}
}
func TestVerifyPublicationIsExclusiveAndBindingCannotRetarget(t *testing.T) {
	s, a := preparedAccess(t)
	trust := trustFixture()
	reviewFixture(t, s, a, trust)
	if err := os.WriteFile(a.KnownHostsFile, []byte(trust.KnownHosts), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Verify(context.Background(), a.ID, trust.VMIdentity, trust.IP, trust.KeyFingerprint, func(string) (*Trust, error) { return trust, nil }); !errors.Is(err, ErrConflict) {
		t.Fatal("accepted unrelated preexisting trust even though it matches", err)
	}
	if err := os.Remove(a.KnownHostsFile); err != nil {
		t.Fatal(err)
	}
	verified, err := s.Verify(context.Background(), a.ID, trust.VMIdentity, trust.IP, trust.KeyFingerprint, func(string) (*Trust, error) { return trust, nil })
	if err != nil || verified.State != "verified" {
		t.Fatal("cannot publish reviewed trust", err)
	}
	next := *trust
	next.VMIdentity = "replacement"
	if _, _, err := s.Review(context.Background(), a.ID, func(string) (*Trust, error) { return &next, nil }); !errors.Is(err, ErrConflict) {
		t.Fatal("bound review retargeted", err)
	}
	if _, err := s.Verify(context.Background(), a.ID, next.VMIdentity, next.IP, next.KeyFingerprint, func(string) (*Trust, error) { return &next, nil }); !errors.Is(err, ErrConflict) {
		t.Fatal("bound verify retargeted", err)
	}
	data, err := os.ReadFile(a.KnownHostsFile)
	if err != nil || string(data) != trust.KnownHosts {
		t.Fatal("bound file changed", err)
	}
}
func TestInterruptedPublicationRecoversOnlyRecordedExactBinding(t *testing.T) {
	for _, existing := range []string{"absent", "matching", "unrelated", "symlink"} {
		t.Run(existing, func(t *testing.T) {
			s, a := preparedAccess(t)
			trust := trustFixture()
			reviewFixture(t, s, a, trust)
			a.State = "publishing"
			a.VMIdentity = trust.VMIdentity
			a.IP = trust.IP
			a.KeyFingerprint = trust.KeyFingerprint
			a.KnownHosts = trust.KnownHosts
			if err := writeRecord(s.root, filepath.Join(filepath.Dir(a.KnownHostsFile), "record.json"), a, true); err != nil {
				t.Fatal(err)
			}
			switch existing {
			case "matching":
				if err := os.WriteFile(a.KnownHostsFile, []byte(trust.KnownHosts), 0600); err != nil {
					t.Fatal(err)
				}
			case "unrelated":
				if err := os.WriteFile(a.KnownHostsFile, []byte("unrelated"), 0600); err != nil {
					t.Fatal(err)
				}
			case "symlink":
				target := filepath.Join(s.root, "other")
				if err := os.WriteFile(target, []byte(trust.KnownHosts), 0600); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(target, a.KnownHostsFile); err != nil {
					t.Fatal(err)
				}
			}
			restarted := NewStore(s.root)
			out, err := restarted.Verify(context.Background(), a.ID, trust.VMIdentity, trust.IP, trust.KeyFingerprint, func(string) (*Trust, error) { return trust, nil })
			if existing == "unrelated" || existing == "symlink" {
				if !errors.Is(err, ErrConflict) {
					t.Fatal("recovered foreign trust", err)
				}
				return
			}
			if err != nil || out.State != "verified" {
				t.Fatal("matching recovery failed", err)
			}
		})
	}
}
func TestConcurrentVerificationKeepsOneExactBinding(t *testing.T) {
	s, a := preparedAccess(t)
	trust := trustFixture()
	reviewFixture(t, s, a, trust)
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for range 2 {
		wg.Go(func() {
			_, err := s.Verify(context.Background(), a.ID, trust.VMIdentity, trust.IP, trust.KeyFingerprint, func(string) (*Trust, error) { return trust, nil })
			errs <- err
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal("identical concurrent verify did not recover", err)
		}
	}
	items, err := s.ListAccess("guest")
	if err != nil || len(items) != 1 || items[0].State != "verified" {
		t.Fatal("lost verified record", err)
	}
	items, err = s.ListAccess("other")
	if err != nil || len(items) != 0 {
		t.Fatal("VM filter mismatch", err)
	}
}

func TestVerificationCannotAcceptAnotherReviewsAddress(t *testing.T) {
	s, a := preparedAccess(t)
	first := trustFixture()
	reviewFixture(t, s, a, first)
	second := *first
	second.IP = "192.0.2.11"
	second.KnownHosts = "192.0.2.11 ssh-ed25519 fixture\n"
	reviewFixture(t, s, a, &second)
	if _, err := s.Verify(context.Background(), a.ID, first.VMIdentity, first.IP, first.KeyFingerprint, func(string) (*Trust, error) { return &second, nil }); !errors.Is(err, ErrConflict) {
		t.Fatal("accepted a different review's address", err)
	}
	if _, err := os.Stat(a.KnownHostsFile); !os.IsNotExist(err) {
		t.Fatal("published unapproved address", err)
	}
	if _, err := s.Verify(context.Background(), a.ID, second.VMIdentity, second.IP, second.KeyFingerprint, func(string) (*Trust, error) { return &second, nil }); err != nil {
		t.Fatal("exact current review rejected", err)
	}
}

func TestManagedTrustRejectsSymlinkedAndPublicAncestors(t *testing.T) {
	for _, level := range []string{"ssh", "access", "intent"} {
		for _, unsafe := range []string{"symlink", "permissions"} {
			t.Run(level+"/"+unsafe, func(t *testing.T) {
				s, a := preparedAccess(t)
				trust := trustFixture()
				reviewFixture(t, s, a, trust)
				dir := filepath.Dir(a.KnownHostsFile)
				if level == "access" {
					dir = filepath.Dir(dir)
				}
				if level == "ssh" {
					dir = filepath.Join(s.root, "ssh")
				}
				if unsafe == "symlink" {
					outside := filepath.Join(t.TempDir(), "moved")
					if err := os.Rename(dir, outside); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(outside, dir); err != nil {
						t.Fatal(err)
					}
				} else {
					if err := os.Chmod(dir, 0755); err != nil {
						t.Fatal(err)
					}
				}
				inspected := false
				if _, err := s.Verify(context.Background(), a.ID, trust.VMIdentity, trust.IP, trust.KeyFingerprint, func(string) (*Trust, error) { inspected = true; return trust, nil }); !errors.Is(err, ErrConflict) {
					t.Fatal("unsafe ancestor accepted", err)
				}
				if inspected {
					t.Fatal("unsafe hierarchy reached guest inspection")
				}
				if _, err := os.Stat(a.KnownHostsFile); !os.IsNotExist(err) {
					t.Fatal("unsafe hierarchy published trust", err)
				}
			})
		}
	}
}

func TestQueuedCreationHonorsCancellationBeforePublication(t *testing.T) {
	for _, operation := range []string{"identity", "access"} {
		t.Run(operation, func(t *testing.T) {
			s, a := preparedAccess(t)
			ctx, cancel := context.WithCancel(context.Background())
			s.mu.Lock()
			started := make(chan struct{})
			done := make(chan error, 1)
			go func() {
				close(started)
				if operation == "identity" {
					_, err := s.CreateIdentity(ctx, "canceled")
					done <- err
				} else {
					_, err := s.CreateAccess(ctx, a.IdentityName, "canceled")
					done <- err
				}
			}()
			<-started
			cancel()
			s.mu.Unlock()
			if err := <-done; !errors.Is(err, context.Canceled) {
				t.Fatal("queued cancellation ignored", err)
			}
			identities, err := s.ListIdentities()
			if err != nil || len(identities) != 1 {
				t.Fatal("cancellation created an identity", err)
			}
			accesses, err := s.ListAccess("")
			if err != nil || len(accesses) != 1 {
				t.Fatal("cancellation reserved another access intent", err)
			}
		})
	}
}

func TestCanceledFreshInspectionNeverPublishesTrust(t *testing.T) {
	s, a := preparedAccess(t)
	trust := trustFixture()
	reviewFixture(t, s, a, trust)
	ctx, cancel := context.WithCancel(context.Background())
	if _, err := s.Verify(ctx, a.ID, trust.VMIdentity, trust.IP, trust.KeyFingerprint, func(string) (*Trust, error) { cancel(); return trust, nil }); !errors.Is(err, context.Canceled) {
		t.Fatal("canceled inspection published", err)
	}
	if _, err := os.Stat(a.KnownHostsFile); !os.IsNotExist(err) {
		t.Fatal("cancellation accepted trust", err)
	}
}
