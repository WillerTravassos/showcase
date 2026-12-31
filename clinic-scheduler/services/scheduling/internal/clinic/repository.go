package clinic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/WillerTravassos/showcase/clinic-scheduler/services/scheduling/internal/db"
)

// uniqueViolation is the Postgres error code for a broken unique constraint.
const uniqueViolation = "23505"

// Repository stores clinics in Postgres: their events, and a projection (a table derived
// from the events, for reading) with the current state. It is safe for concurrent use.
//
// shortcut: nothing rebuilds the projection from the events; add a rebuild when a change to
// state needs one.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository returns a [Repository] that uses pool, which the caller closes.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// Find returns the clinic for reading, from the projection. It returns [ErrNotFound] when
// there is none.
func (r *Repository) Find(ctx context.Context, id ID) (*Clinic, error) {
	row, err := db.New(r.pool).GetClinic(ctx, id.String())
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find clinic %s: %w", id, err)
	}

	c := &Clinic{id: id, version: int(row.Version)}
	if err = json.Unmarshal(row.State, &c.state); err != nil {
		return nil, fmt.Errorf("decode the state of clinic %s: %w", id, err)
	}

	return c, nil
}

// Summary is what identifies a clinic to a patient.
type Summary struct {
	ID   ID
	Name string
}

// List returns every clinic, in name order, from the projection.
func (r *Repository) List(ctx context.Context) ([]Summary, error) {
	rows, err := db.New(r.pool).ListClinics(ctx)
	if err != nil {
		return nil, fmt.Errorf("list clinics: %w", err)
	}

	clinics := make([]Summary, 0, len(rows))
	for _, row := range rows {
		clinics = append(clinics, Summary{ID: ID(row.ID), Name: row.Name})
	}

	return clinics, nil
}

// Load returns the clinic for changing, from its events. It returns [ErrNotFound] when
// there is none.
func (r *Repository) Load(ctx context.Context, id ID) (*Clinic, error) {
	rows, err := db.New(r.pool).ListEvents(ctx, id.String())
	if err != nil {
		return nil, fmt.Errorf("load the events of clinic %s: %w", id, err)
	}

	if len(rows) == 0 {
		return nil, ErrNotFound
	}

	c := &Clinic{id: id}

	for _, row := range rows {
		if err = c.replay(row.Type, row.Payload); err != nil {
			return nil, fmt.Errorf("load clinic %s: %w", id, err)
		}
	}

	return c, nil
}

// Save appends the clinic's new events and updates the projection in one transaction. It
// returns [ErrConflict], and saves nothing, when another change was saved since the clinic
// was loaded, or when a new clinic's reference is already in use.
func (r *Repository) Save(ctx context.Context, c *Clinic) error {
	if len(c.changes) == 0 {
		return nil
	}

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error { return c.saveIn(ctx, db.New(tx)) })
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == uniqueViolation {
		return ErrConflict
	}

	if err != nil {
		return fmt.Errorf("save clinic %s: %w", c.id, err)
	}

	c.changes = nil

	return nil
}

func (c *Clinic) saveIn(ctx context.Context, queries *db.Queries) error {
	saved := c.version - len(c.changes)

	for i, e := range c.changes {
		payload, err := json.Marshal(e)
		if err != nil {
			return fmt.Errorf("encode %s: %w", e.eventType(), err)
		}

		err = queries.AppendEvent(ctx, db.AppendEventParams{
			AggregateID: c.id.String(),
			Version:     int64(saved + i + 1),
			Type:        e.eventType(),
			Payload:     payload,
		})
		if err != nil {
			return fmt.Errorf("append %s: %w", e.eventType(), err)
		}
	}

	current, err := json.Marshal(c.state)
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}

	err = queries.SaveClinic(ctx, db.SaveClinicParams{ID: c.id.String(), Version: int64(c.version), State: current})
	if err != nil {
		return fmt.Errorf("update projection: %w", err)
	}

	return nil
}
