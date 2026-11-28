package blueprints

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"sync"
	"testing"

	"github.com/openctl/openctl/internal/controller/operations"
	"github.com/openctl/openctl/internal/controller/storage"
)

func fixture(t *testing.T) (*Store, *sql.DB, *Deployment) {
	t.Helper()
	ctx := context.Background()
	db, err := storage.Open(ctx, filepath.Join(t.TempDir(), "blueprints.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	s := New(db)
	def := baseDefinition(t)
	b, err := s.SaveBlueprint(ctx, Blueprint{Name: "base", Definition: def}, "", true)
	if err != nil {
		t.Fatal(err)
	}
	values, steps, err := Render(def, map[string]any{"name": "one", "input": map[string]any{"$secret": map[string]any{"file": "never-read"}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	d, err := s.CreateDeployment(ctx, Deployment{Name: "instance", BlueprintName: b.Name, BlueprintRevision: b.Revision, Parameters: values, Steps: steps})
	if err != nil {
		t.Fatal(err)
	}
	return s, db, d
}
func TestOptimisticRevisionAndImmutableSnapshot(t *testing.T) {
	s, db, d := fixture(t)
	ctx := context.Background()
	b, err := s.GetBlueprint(ctx, "base")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveBlueprint(ctx, *b, "", true); !errors.Is(err, ErrConflict) {
		t.Fatalf("blind create: %v", err)
	}
	if _, err := s.SaveBlueprint(ctx, *b, "wrong", false); !errors.Is(err, ErrConflict) {
		t.Fatalf("revision accepted: %v", err)
	}
	b.Description = "edited"
	next, err := s.SaveBlueprint(ctx, *b, b.Revision, false)
	if err != nil {
		t.Fatal(err)
	}
	if next.Revision == b.Revision || next.CreatedAt != b.CreatedAt {
		t.Fatal("revision/timestamp invalid")
	}
	if err := s.DeleteBlueprint(ctx, "base", b.Revision); !errors.Is(err, ErrConflict) {
		t.Fatal("stale delete accepted")
	}
	if err := s.DeleteBlueprint(ctx, "base", next.Revision); err != nil {
		t.Fatal(err)
	}
	reopened := New(db)
	saved, err := reopened.GetDeployment(ctx, d.Name)
	if err != nil {
		t.Fatal(err)
	}
	if saved.BlueprintRevision != d.BlueprintRevision || saved.Steps[0].IntentRevision != d.Steps[0].IntentRevision || saved.Steps[0].Resource.Metadata.Name != "one" {
		t.Fatal("definition edit mutated snapshot")
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM operations`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("creation/reopen submitted work: %d %v", n, err)
	}
	if _, err := s.CreateDeployment(ctx, *d); err == nil {
		t.Fatal("duplicate instance accepted")
	}
}
func TestUnknownAssociationSurvivesReloadAndFencesActorFlagsAndKeys(t *testing.T) {
	s, db, d := fixture(t)
	ctx := context.Background()
	step := d.Steps[0]
	a := Attempt{RequestID: "lost-ack", Actor: "alice", AllowDestructive: true}
	if _, err := s.Associate(ctx, d.Name, step.ID, "wrong", a); !errors.Is(err, ErrConflict) {
		t.Fatal("wrong intent accepted")
	}
	if _, err := s.Associate(ctx, d.Name, step.ID, step.IntentRevision, a); err != nil {
		t.Fatal(err)
	}
	reopened := New(db)
	attempts, err := reopened.Attempts(ctx, d.Name, step.ID)
	if err != nil || len(attempts) != 1 {
		t.Fatalf("association not durable: %v %v", attempts, err)
	}
	if op, state, err := reopened.Lookup(ctx, &step, attempts[0]); err != nil || op != nil || state != "unknown" {
		t.Fatalf("unknown fabricated status: %v %s %v", op, state, err)
	}
	if _, err := reopened.Associate(ctx, d.Name, step.ID, step.IntentRevision, a); err != nil {
		t.Fatal("same-key retransmission blocked", err)
	}
	for _, changed := range []Attempt{{RequestID: "fresh", Actor: "alice", AllowDestructive: true}, {RequestID: a.RequestID, Actor: "bob", AllowDestructive: true}, {RequestID: a.RequestID, Actor: "alice"}} {
		if _, err := reopened.Associate(ctx, d.Name, step.ID, step.IntentRevision, changed); !errors.Is(err, ErrBlocked) {
			t.Fatalf("changed uncertain attempt accepted: %+v %v", changed, err)
		}
	}
	if err := s.DeleteDeployment(ctx, d.Name, true); !errors.Is(err, ErrBlocked) {
		t.Fatal("unknown association deletion accepted")
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM operation_requests`).Scan(&n); err != nil || n != 0 {
		t.Fatal("association admitted native work")
	}
}
func TestCompetingAttemptKeysSerialize(t *testing.T) {
	s, _, d := fixture(t)
	step := d.Steps[0]
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, key := range []string{"left", "right"} {
		wg.Add(1)
		go func(key string) {
			defer wg.Done()
			<-start
			_, err := s.Associate(context.Background(), d.Name, step.ID, step.IntentRevision, Attempt{RequestID: key, Actor: "alice"})
			results <- err
		}(key)
	}
	close(start)
	wg.Wait()
	close(results)
	wins := 0
	for err := range results {
		if err == nil {
			wins++
		} else if !errors.Is(err, ErrBlocked) {
			t.Fatal(err)
		}
	}
	if wins != 1 {
		t.Fatalf("admitted %d associations", wins)
	}
}
func accept(t *testing.T, s *Store, db *sql.DB, d *Deployment, a Attempt, status string) *operations.Operation {
	t.Helper()
	ctx := context.Background()
	step := d.Steps[0]
	if _, err := s.Associate(ctx, d.Name, step.ID, step.IntentRevision, a); err != nil {
		t.Fatal(err)
	}
	binding, err := operations.NewApplyRequest(a.RequestID, a.Actor, step.Resource, step.CreateOnly, a.AllowDestructive, a.BreakCluster)
	if err != nil {
		t.Fatal(err)
	}
	op, _, err := operations.New(db, 0).SubmitRequest(ctx, &operations.Operation{Type: operations.TypeApply, APIVersion: step.Resource.APIVersion, Kind: step.Resource.Kind, ResourceName: step.Resource.Metadata.Name, ManifestJSON: `{}`, CreateOnly: step.CreateOnly}, binding)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE operations SET status=? WHERE id=?`, status, op.ID); err != nil {
		t.Fatal(err)
	}
	return op
}
func TestFreshAttemptRequiresProvenNativeFailure(t *testing.T) {
	for _, state := range []string{operations.StatusPending, operations.StatusRunning, operations.StatusSucceeded, operations.StatusFailed, operations.StatusInterrupted, operations.StatusCancelled} {
		t.Run(state, func(t *testing.T) {
			s, db, d := fixture(t)
			a := Attempt{RequestID: "first", Actor: "alice"}
			accept(t, s, db, d, a, state)
			_, err := s.Associate(context.Background(), d.Name, d.Steps[0].ID, d.Steps[0].IntentRevision, Attempt{RequestID: "fresh", Actor: "alice"})
			allowed := state == operations.StatusFailed || state == operations.StatusInterrupted || state == operations.StatusCancelled
			if allowed && err != nil {
				t.Fatal(err)
			}
			if !allowed && !errors.Is(err, ErrBlocked) {
				t.Fatalf("fresh key allowed for %s: %v", state, err)
			}
		})
	}
}
func TestRecoveryRejectsWrongRootAndPreservesPruning(t *testing.T) {
	s, db, d := fixture(t)
	ctx := context.Background()
	op := accept(t, s, db, d, Attempt{RequestID: "request", Actor: "alice"}, operations.StatusFailed)
	attempts, err := s.Attempts(ctx, d.Name, d.Steps[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE operations SET resource_name='replacement' WHERE id=?`, op.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Lookup(ctx, &d.Steps[0], attempts[0]); !errors.Is(err, ErrBlocked) {
		t.Fatal("wrong target accepted")
	}
	if _, err := db.Exec(`DELETE FROM operations WHERE id=?`, op.ID); err != nil {
		t.Fatal(err)
	}
	recovered, state, err := s.Lookup(ctx, &d.Steps[0], attempts[0])
	if err != nil || state != "pruned" || recovered.ID != op.ID {
		t.Fatalf("pruned history lost: %v %s %v", recovered, state, err)
	}
	if _, err := s.Associate(ctx, d.Name, d.Steps[0].ID, d.Steps[0].IntentRevision, Attempt{RequestID: "fresh", Actor: "alice"}); !errors.Is(err, ErrBlocked) {
		t.Fatal("pruned history treated as failure")
	}
	if err := s.DeleteDeployment(ctx, d.Name, true); !errors.Is(err, ErrBlocked) {
		t.Fatal("pruned history deletion accepted")
	}
}
func TestRecordDeletionPreservesNativeHistory(t *testing.T) {
	s, db, d := fixture(t)
	ctx := context.Background()
	accept(t, s, db, d, Attempt{RequestID: "request", Actor: "alice"}, operations.StatusSucceeded)
	if err := s.DeleteDeployment(ctx, d.Name, false); !errors.Is(err, ErrInvalid) {
		t.Fatal("deletion did not require confirmation")
	}
	if err := s.DeleteDeployment(ctx, d.Name, true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetDeployment(ctx, d.Name); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("bookkeeping remains")
	}
	if _, err := operations.New(db, 0).GetByRequest(ctx, "request"); err != nil {
		t.Fatal("native history deleted", err)
	}
}
