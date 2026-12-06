package db

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"monitoring/internal/model"
)

// OpenIncident retourne l'incident en cours d'un monitor, ou nil.
func (s *Store) OpenIncident(ctx context.Context, monitorID model.ID) (*model.Incident, error) {
	var i model.Incident
	err := s.DB.QueryRowContext(ctx, `SELECT id, monitor_id, started_at, last_error, kind
		FROM incidents WHERE monitor_id=$1 AND resolved_at IS NULL`, monitorID).
		Scan(&i.ID, &i.MonitorID, &i.StartedAt, &i.LastError, &i.Kind)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &i, err
}

// StartIncident ouvre un incident (un seul à la fois par monitor : l'index unique ignore le doublon).
func (s *Store) StartIncident(ctx context.Context, monitorID model.ID, kind, msg string, startedAt time.Time) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO incidents (monitor_id, started_at, last_error, kind)
		VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING`, monitorID, startedAt, msg, kind)
	return err
}

func (s *Store) UpdateIncidentError(ctx context.Context, id model.ID, msg string) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE incidents SET last_error=$2 WHERE id=$1`, id, msg)
	return err
}

func (s *Store) ResolveIncident(ctx context.Context, id model.ID, at time.Time) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE incidents SET resolved_at=$2 WHERE id=$1`, id, at)
	return err
}
