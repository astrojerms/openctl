package blueprints

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/openctl/openctl/internal/controller/operations"
)

var ErrConflict = errors.New("name or revision conflicts with saved record")
var ErrBlocked = errors.New("attempt is uncertain, active, successful, or belongs to another actor/intent; recover the exact request")
var ErrInvalid = errors.New("invalid name, revision, or request")

type Blueprint struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Revision    string         `json:"revision"`
	Definition  map[string]any `json:"definition"`
	CreatedAt   string         `json:"createdAt"`
	UpdatedAt   string         `json:"updatedAt"`
}
type Deployment struct {
	Name              string         `json:"name"`
	BlueprintName     string         `json:"blueprintName"`
	BlueprintRevision string         `json:"blueprintRevision"`
	Parameters        map[string]any `json:"parameters"`
	Steps             []Step         `json:"steps"`
	CreatedAt         string         `json:"createdAt"`
}
type Attempt struct {
	RequestID        string
	Actor            string
	IntentHash       string
	AllowDestructive bool
	BreakCluster     bool
	AssociatedAt     string
}
type Store struct{ db *sql.DB }

func New(db *sql.DB) *Store { return &Store{db: db} }
func token() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}
func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func (s *Store) GetBlueprint(ctx context.Context, name string) (*Blueprint, error) {
	var data string
	if err := s.db.QueryRowContext(ctx, `SELECT document_json FROM blueprint_definitions WHERE name=?`, name).Scan(&data); err != nil {
		return nil, err
	}
	var out Blueprint
	if err := json.Unmarshal([]byte(data), &out); err != nil {
		return nil, err
	}
	return &out, nil
}
func (s *Store) ListBlueprints(ctx context.Context) ([]*Blueprint, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT document_json FROM blueprint_definitions ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*Blueprint{}
	for rows.Next() {
		var data string
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		var b Blueprint
		if err := json.Unmarshal([]byte(data), &b); err != nil {
			return nil, err
		}
		out = append(out, &b)
	}
	return out, rows.Err()
}
func (s *Store) SaveBlueprint(ctx context.Context, b Blueprint, expected string, create bool) (*Blueprint, error) {
	if !ValidName(b.Name) || (!create && expected == "") || (create && expected != "") || len(b.Description) > 4096 {
		return nil, ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	b.Revision = token()
	b.UpdatedAt = now()
	b.CreatedAt = b.UpdatedAt
	if !create {
		var data string
		if err := tx.QueryRowContext(ctx, `SELECT document_json FROM blueprint_definitions WHERE name=? AND revision=?`, b.Name, expected).Scan(&data); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrConflict
			}
			return nil, err
		}
		var old Blueprint
		if err := json.Unmarshal([]byte(data), &old); err != nil {
			return nil, err
		}
		b.CreatedAt = old.CreatedAt
	}
	data, err := json.Marshal(b)
	if err != nil {
		return nil, err
	}
	var result sql.Result
	if create {
		result, err = tx.ExecContext(ctx, `INSERT INTO blueprint_definitions(name,revision,document_json) VALUES(?,?,?) ON CONFLICT(name) DO NOTHING`, b.Name, b.Revision, string(data))
	} else {
		result, err = tx.ExecContext(ctx, `UPDATE blueprint_definitions SET revision=?,document_json=? WHERE name=? AND revision=?`, b.Revision, string(data), b.Name, expected)
	}
	if err != nil {
		return nil, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 1 {
		return nil, ErrConflict
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &b, nil
}
func (s *Store) DeleteBlueprint(ctx context.Context, name, expected string) error {
	if expected == "" {
		return ErrInvalid
	}
	result, err := s.db.ExecContext(ctx, `DELETE FROM blueprint_definitions WHERE name=? AND revision=?`, name, expected)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrConflict
	}
	return nil
}
func (s *Store) CreateDeployment(ctx context.Context, d Deployment) (*Deployment, error) {
	if !ValidName(d.Name) || d.BlueprintRevision == "" {
		return nil, ErrInvalid
	}
	d.CreatedAt = now()
	data, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	// The rendered revision must still be current at snapshot publication.
	var revision string
	if err := tx.QueryRowContext(ctx, `SELECT revision FROM blueprint_definitions WHERE name=?`, d.BlueprintName).Scan(&revision); err != nil {
		return nil, err
	}
	if revision != d.BlueprintRevision {
		return nil, ErrConflict
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO named_deployments(name,snapshot_json) VALUES(?,?) ON CONFLICT(name) DO NOTHING`, d.Name, string(data))
	if err != nil {
		return nil, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 1 {
		return nil, ErrConflict
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &d, nil
}
func loadDeployment(ctx context.Context, q querier, name string) (*Deployment, error) {
	var data string
	if err := q.QueryRowContext(ctx, `SELECT snapshot_json FROM named_deployments WHERE name=?`, name).Scan(&data); err != nil {
		return nil, err
	}
	var d Deployment
	if err := json.Unmarshal([]byte(data), &d); err != nil {
		return nil, err
	}
	return &d, nil
}
func (s *Store) GetDeployment(ctx context.Context, name string) (*Deployment, error) {
	return loadDeployment(ctx, s.db, name)
}
func (s *Store) ListDeployments(ctx context.Context) ([]*Deployment, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT snapshot_json FROM named_deployments ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*Deployment{}
	for rows.Next() {
		var data string
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		var d Deployment
		if err := json.Unmarshal([]byte(data), &d); err != nil {
			return nil, err
		}
		out = append(out, &d)
	}
	return out, rows.Err()
}
func FindStep(d *Deployment, id string) (*Step, error) {
	for i := range d.Steps {
		if d.Steps[i].ID == id {
			return &d.Steps[i], nil
		}
	}
	return nil, sql.ErrNoRows
}

type querier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func scanAttempt(row interface{ Scan(...any) error }) (Attempt, error) {
	var a Attempt
	err := row.Scan(&a.RequestID, &a.Actor, &a.IntentHash, &a.AllowDestructive, &a.BreakCluster, &a.AssociatedAt)
	return a, err
}

const attemptColumns = `request_id,actor,intent_hash,allow_destructive,break_cluster,associated_at`

func (s *Store) Attempts(ctx context.Context, name, id string) ([]Attempt, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+attemptColumns+` FROM deployment_attempts WHERE deployment_name=? AND step_id=? ORDER BY sequence`, name, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Attempt{}
	for rows.Next() {
		a, err := scanAttempt(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// Lookup verifies ledger binding and root identity, without admitting or scanning anything.
// The returned operation contains only durable native observations.
func lookup(ctx context.Context, q querier, step *Step, a Attempt) (*operations.Operation, string, error) {
	binding, err := operations.NewApplyRequest(a.RequestID, a.Actor, step.Resource, step.CreateOnly, a.AllowDestructive, a.BreakCluster)
	if err != nil || binding.IntentHash != a.IntentHash {
		return nil, "", ErrBlocked
	}
	var actor, hash, id string
	err = q.QueryRowContext(ctx, `SELECT actor,intent_hash,operation_id FROM operation_requests WHERE request_id=?`, a.RequestID).Scan(&actor, &hash, &id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "unknown", nil
	}
	if err != nil {
		return nil, "", err
	}
	if actor != a.Actor || hash != a.IntentHash {
		return nil, "", ErrBlocked
	}
	op := &operations.Operation{ID: id, RequestID: a.RequestID}
	err = q.QueryRowContext(ctx, `SELECT COALESCE(parent_id,''),type,api_version,kind,resource_name,status,create_only FROM operations WHERE id=?`, id).Scan(&op.ParentID, &op.Type, &op.APIVersion, &op.Kind, &op.ResourceName, &op.Status, &op.CreateOnly)
	if errors.Is(err, sql.ErrNoRows) {
		return op, "pruned", nil
	}
	if err != nil {
		return nil, "", err
	}
	if op.ParentID != "" || op.Type != operations.TypeApply || op.APIVersion != step.Resource.APIVersion || op.Kind != step.Resource.Kind || op.ResourceName != step.Resource.Metadata.Name || op.CreateOnly != step.CreateOnly {
		return nil, "", ErrBlocked
	}
	return op, "accepted", nil
}
func (s *Store) Lookup(ctx context.Context, step *Step, a Attempt) (*operations.Operation, string, error) {
	return lookup(ctx, s.db, step, a)
}
func retryable(op *operations.Operation, state string) bool {
	return state == "accepted" && op != nil && (op.Status == operations.StatusFailed || op.Status == operations.StatusInterrupted || op.Status == operations.StatusCancelled)
}

// Associate commits the exact request before native admission. Unknown associations
// intentionally remain uncertain: neither a response error nor absence proves failure.
func (s *Store) Associate(ctx context.Context, name, id, revision string, a Attempt) (*Step, error) {
	if a.RequestID == "" || a.Actor == "" || operations.ValidateRequestID(a.RequestID) != nil {
		return nil, ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	d, err := loadDeployment(ctx, tx, name)
	if err != nil {
		return nil, err
	}
	step, err := FindStep(d, id)
	if err != nil {
		return nil, err
	}
	if revision == "" || revision != step.IntentRevision {
		return nil, ErrConflict
	}
	binding, err := operations.NewApplyRequest(a.RequestID, a.Actor, step.Resource, step.CreateOnly, a.AllowDestructive, a.BreakCluster)
	if err != nil {
		return nil, err
	}
	a.IntentHash = binding.IntentHash
	previous, err := scanAttempt(tx.QueryRowContext(ctx, `SELECT `+attemptColumns+` FROM deployment_attempts WHERE deployment_name=? AND step_id=? ORDER BY sequence DESC LIMIT 1`, name, id))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if err == nil {
		if previous.RequestID == a.RequestID {
			if previous.Actor != a.Actor || previous.IntentHash != a.IntentHash || previous.AllowDestructive != a.AllowDestructive || previous.BreakCluster != a.BreakCluster {
				return nil, ErrBlocked
			}
			if _, _, err := lookup(ctx, tx, step, previous); err != nil {
				return nil, err
			}
			return step, tx.Commit()
		}
		op, state, err := lookup(ctx, tx, step, previous)
		if err != nil {
			return nil, err
		}
		if !retryable(op, state) {
			return nil, ErrBlocked
		}
	}
	// A step key cannot alias another deployment or independently accepted work.
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM deployment_attempts WHERE request_id=?) + (SELECT count(*) FROM operation_requests WHERE request_id=?)`, a.RequestID, a.RequestID).Scan(&count); err != nil {
		return nil, err
	}
	if count != 0 {
		return nil, ErrBlocked
	}
	a.AssociatedAt = now()
	_, err = tx.ExecContext(ctx, `INSERT INTO deployment_attempts(deployment_name,step_id,request_id,actor,intent_hash,allow_destructive,break_cluster,associated_at) VALUES(?,?,?,?,?,?,?,?)`, name, id, a.RequestID, a.Actor, a.IntentHash, a.AllowDestructive, a.BreakCluster, a.AssociatedAt)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return step, nil
}
func (s *Store) DeleteDeployment(ctx context.Context, name string, confirmed bool) error {
	if !confirmed {
		return fmt.Errorf("%w: confirm_record_only is required", ErrInvalid)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	d, err := loadDeployment(ctx, tx, name)
	if err != nil {
		return err
	}
	for i := range d.Steps {
		step := &d.Steps[i]
		a, err := scanAttempt(tx.QueryRowContext(ctx, `SELECT `+attemptColumns+` FROM deployment_attempts WHERE deployment_name=? AND step_id=? ORDER BY sequence DESC LIMIT 1`, name, step.ID))
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		op, state, err := lookup(ctx, tx, step, a)
		if err != nil {
			return err
		}
		if state != "accepted" || !op.IsTerminal() {
			return ErrBlocked
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM named_deployments WHERE name=?`, name); err != nil {
		return err
	}
	return tx.Commit()
}
