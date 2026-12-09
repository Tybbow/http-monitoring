package db

import (
	"context"
	"database/sql"
	"errors"

	"monitoring/internal/model"
)

// Réglages de l'application et statistiques de l'espace d'administration.

const settingPresentation = "presentation"

// Presentation : la page d'accueil est-elle la page de présentation (mode public) ? Faux par défaut (mode interne).
func (s *Store) Presentation(ctx context.Context) (bool, error) {
	var v string
	err := s.DB.QueryRowContext(ctx, `SELECT value FROM app_settings WHERE key = $1`, settingPresentation).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return v == "true", err
}

// SetPresentation active ou désactive la page de présentation.
func (s *Store) SetPresentation(ctx context.Context, on bool) error {
	v := "false"
	if on {
		v = "true"
	}
	_, err := s.DB.ExecContext(ctx, `INSERT INTO app_settings (key, value) VALUES ($1, $2)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`, settingPresentation, v)
	return err
}

// estimatedChecks : nombre de mesures d'après les statistiques de PostgreSQL (instantané, même sur des millions de
// lignes) ; jamais inférieur au nombre réel des dernières 24 h, pour une base trop récente pour avoir des statistiques.
func (s *Store) estimatedChecks(ctx context.Context, last24h int64) (int64, error) {
	var n int64
	err := s.DB.QueryRowContext(ctx, `SELECT COALESCE(sum(GREATEST(c.reltuples, 0)), 0)::bigint
		FROM pg_partition_tree('checks') t JOIN pg_class c ON c.oid = t.relid WHERE t.isleaf`).Scan(&n)
	if last24h > n {
		n = last24h
	}
	return n, err
}

// SiteInfo : les compteurs publics de la page de présentation, et le mode.
func (s *Store) SiteInfo(ctx context.Context) (model.SiteInfo, error) {
	var in model.SiteInfo
	var err error
	if in.Presentation, err = s.Presentation(ctx); err != nil {
		return in, err
	}
	var last24h int64
	if err = s.DB.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM domains), (SELECT COUNT(*) FROM monitors),
		(SELECT COUNT(*) FROM checks WHERE checked_at > now() - interval '24 hours')`).Scan(&in.Domains, &in.Monitors, &last24h); err != nil {
		return in, err
	}
	in.Checks, err = s.estimatedChecks(ctx, last24h)
	return in, err
}

// AdminStats : les chiffres du tableau de bord de l'administration.
func (s *Store) AdminStats(ctx context.Context) (model.AdminStats, error) {
	var a model.AdminStats
	var err error
	if a.Presentation, err = s.Presentation(ctx); err != nil {
		return a, err
	}
	if err = s.DB.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM domains),
		(SELECT COUNT(*) FROM monitors),
		(SELECT COUNT(*) FROM monitors WHERE enabled),
		(SELECT MIN(interval_seconds) FROM monitors WHERE enabled),
		(SELECT COUNT(*) FROM checks WHERE checked_at > now() - interval '24 hours'),
		(SELECT MAX(checked_at) FROM checks WHERE checked_at > now() - interval '24 hours'),
		(SELECT COUNT(*) FROM incidents WHERE resolved_at IS NULL),
		(SELECT COUNT(*) FROM incidents WHERE resolved_at IS NULL AND kind = 'down'),
		(SELECT COUNT(*) FROM incidents WHERE resolved_at IS NULL AND kind = 'slow'),
		(SELECT COUNT(*) FROM incidents WHERE started_at > now() - interval '24 hours'),
		(SELECT COUNT(*) FROM subscribers),
		(SELECT COUNT(*) FROM subscribers WHERE confirmed_at IS NOT NULL),
		pg_database_size(current_database())`).
		Scan(&a.Domains, &a.Monitors.Total, &a.Monitors.Active, &a.FastestInterval, &a.Checks.Last24h, &a.LastCheckAt,
			&a.Incidents.Open, &a.Incidents.OpenDown, &a.Incidents.OpenSlow, &a.Incidents.Last24h,
			&a.Subscribers.Total, &a.Subscribers.Confirmed, &a.DatabaseBytes); err != nil {
		return a, err
	}
	a.Monitors.Paused = a.Monitors.Total - a.Monitors.Active
	a.Subscribers.Pending = a.Subscribers.Total - a.Subscribers.Confirmed
	a.Checks.Total, err = s.estimatedChecks(ctx, a.Checks.Last24h)
	return a, err
}
