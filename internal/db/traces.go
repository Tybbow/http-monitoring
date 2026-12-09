package db

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"monitoring/internal/model"
)

// Pages gardées : voir la table check_traces. Le contenu est un bloc compressé que le paquet probe sait écrire et lire.

const (
	settingTraceKeep = "trace_keep_hours"
	// DefaultTraceKeepHours : combien de temps une requête réussie garde sa page (celle d'un échec reste autant que la mesure).
	DefaultTraceKeepHours = 48
	MaxTraceKeepHours     = 24 * 30
)

// InsertTrace range la page d'une requête déjà enregistrée.
func (s *Store) InsertTrace(ctx context.Context, c model.Check, rawSize int, truncated bool, data []byte) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO check_traces (check_id, checked_at, success, size_bytes, truncated, data)
		VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (check_id) DO NOTHING`, c.ID, c.CheckedAt, c.Success, rawSize, truncated, data)
	return err
}

// GetTrace lit la page d'une requête de cette URL ; sql.ErrNoRows si elle n'a pas été gardée.
func (s *Store) GetTrace(ctx context.Context, monitorID, checkID model.ID) (data []byte, truncated bool, err error) {
	err = s.DB.QueryRowContext(ctx, `SELECT t.data, t.truncated FROM check_traces t
		JOIN checks c ON c.id = t.check_id AND c.checked_at = t.checked_at WHERE t.check_id = $1 AND c.monitor_id = $2`, checkID, monitorID).Scan(&data, &truncated)
	return data, truncated, err
}

// TracedChecks : parmi ces requêtes, celles dont la page est gardée.
func (s *Store) TracedChecks(ctx context.Context, ids []model.ID) (map[model.ID]bool, error) {
	out := map[model.ID]bool{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT check_id FROM check_traces WHERE check_id = ANY($1::bigint[])`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id model.ID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// PurgeTraces supprime les pages des requêtes réussies plus anciennes que keep. Celles des échecs s'en vont avec leur mesure.
func (s *Store) PurgeTraces(ctx context.Context, keep time.Duration) (int64, error) {
	res, err := s.DB.ExecContext(ctx, `DELETE FROM check_traces WHERE success AND checked_at < $1`, time.Now().Add(-keep))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// TraceKeepHours : la durée réglée dans Paramètres, ou celle par défaut.
func (s *Store) TraceKeepHours(ctx context.Context) (int, error) {
	v, found, err := s.Setting(ctx, settingTraceKeep)
	if err != nil || !found {
		return DefaultTraceKeepHours, err
	}
	h, err := strconv.Atoi(v)
	if err != nil || h < 1 || h > MaxTraceKeepHours {
		return DefaultTraceKeepHours, nil
	}
	return h, nil
}

func (s *Store) SetTraceKeepHours(ctx context.Context, hours int) error {
	return s.SetSetting(ctx, settingTraceKeep, strconv.Itoa(hours))
}

// TraceStats : place prise par les pages gardées (octets, index compris) et leur nombre. Instantané : au-delà de 256 Mo,
// le nombre est une estimation de PostgreSQL, sans comptage de la table.
func (s *Store) TraceStats(ctx context.Context) (bytes, count int64, err error) {
	err = s.DB.QueryRowContext(ctx, `SELECT pg_total_relation_size('check_traces'),
		COALESCE((SELECT GREATEST(reltuples, 0)::bigint FROM pg_class WHERE relname = 'check_traces'), 0)`).Scan(&bytes, &count)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, nil
	}
	// Tant que PostgreSQL n'a pas fait ses statistiques, l'estimation vaut 0 : sur une petite table, on compte pour de vrai.
	if err == nil && bytes < 256<<20 {
		err = s.DB.QueryRowContext(ctx, `SELECT count(*) FROM check_traces`).Scan(&count)
	}
	return bytes, count, err
}
