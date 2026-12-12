package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"monitoring/internal/model"
)

// Conservation des mesures : trois niveaux de précision. Les mesures brutes (checks) sont gardées RawDays jours ; chaque
// heure puis chaque jour terminé en est tiré un cumul (checks_hourly, checks_daily) qui reste bien après la purge des
// mesures brutes. Les cumuls sont calculés depuis les mesures brutes, jamais depuis d'autres cumuls : le minimum, le
// maximum et le p95 de chaque tranche sont donc exacts.

const settingRetention = "retention"

// oldestCheckSQL : la plus ancienne mesure brute, lue dans l'index de chaque URL (un min() sur toute la table la
// parcourrait en entier).
const oldestCheckSQL = `SELECT min(x) FROM (SELECT (SELECT min(checked_at) FROM checks WHERE monitor_id = m.id) AS x FROM monitors m) s`

const (
	hourlyTable = "checks_hourly"
	dailyTable  = "checks_daily"
)

// Retention lit la conservation réglée dans Paramètres ; sans réglage, celle d'origine.
func (s *Store) Retention(ctx context.Context) (model.Retention, error) {
	r := model.DefaultRetention()
	raw, found, err := s.Setting(ctx, settingRetention)
	if err != nil || !found {
		return r, err
	}
	if err := json.Unmarshal([]byte(raw), &r); err != nil || ValidRetention(r) != nil {
		return model.DefaultRetention(), nil // réglage illisible : on garde les mesures plutôt que de les purger à tort
	}
	return r, nil
}

// ValidRetention vérifie une conservation. Les durées s'entendent depuis maintenant : les heures et les jours gardés
// doivent donc couvrir au moins les mesures brutes, sinon il y aurait un trou.
func ValidRetention(r model.Retention) error {
	switch {
	case r.RawDays < 2 || r.RawDays > 3650:
		return invalid("mesures brutes : entre 2 et 3650 jours")
	case r.HourlyDays != 0 && (r.HourlyDays < r.RawDays || r.HourlyDays > 3650):
		return invalid("cumuls d'une heure : 0 (aucun) ou entre la durée des mesures brutes et 3650 jours")
	case r.DailyDays != 0 && (r.DailyDays < r.RawDays || r.DailyDays < r.HourlyDays || r.DailyDays > 36500):
		return invalid("cumuls d'un jour : 0 (sans limite) ou au moins la durée des cumuls d'une heure, jusqu'à 36500 jours")
	}
	return nil
}

// SetRetention enregistre la conservation.
func (s *Store) SetRetention(ctx context.Context, r model.Retention) error {
	if err := ValidRetention(r); err != nil {
		return err
	}
	raw, _ := json.Marshal(r)
	return s.SetSetting(ctx, settingRetention, string(raw))
}

// ResetRetention revient à la conservation d'origine.
func (s *Store) ResetRetention(ctx context.Context) error {
	return s.DeleteSetting(ctx, settingRetention)
}

// RollupChecks calcule les cumuls des heures et des jours terminés depuis le dernier calcul. À appeler avant la purge :
// une tranche doit être cumulée avant que ses mesures brutes disparaissent. Sans cumuls d'une heure (HourlyDays = 0),
// seuls les jours sont calculés.
func (s *Store) RollupChecks(ctx context.Context, r model.Retention) error {
	if r.HourlyDays > 0 {
		if err := s.rollup(ctx, hourlyTable, time.Hour); err != nil {
			return fmt.Errorf("cumuls d'une heure : %w", err)
		}
	}
	if err := s.rollup(ctx, dailyTable, 24*time.Hour); err != nil {
		return fmt.Errorf("cumuls d'un jour : %w", err)
	}
	return nil
}

// rollup cumule les mesures des tranches terminées de `step`, depuis la dernière tranche déjà cumulée (recalculée, au cas
// où une mesure serait arrivée après) ou, la première fois, depuis la plus ancienne mesure. Une tranche déjà cumulée n'est
// remplacée que par un cumul qui compte plus de requêtes : des mesures purgées entre-temps ne l'appauvrissent jamais.
func (s *Store) rollup(ctx context.Context, table string, step time.Duration) error {
	var last sql.NullTime
	if err := s.DB.QueryRowContext(ctx, `SELECT max(t) FROM `+table).Scan(&last); err != nil {
		return err
	}
	var from time.Time
	if last.Valid {
		from = last.Time
	} else {
		var first sql.NullTime
		if err := s.DB.QueryRowContext(ctx, oldestCheckSQL).Scan(&first); err != nil || !first.Valid {
			return err
		}
		from = first.Time.Truncate(step)
	}
	to := time.Now().Truncate(step) // la tranche en cours n'est pas finie
	if !from.Before(to) {
		return nil
	}
	_, err := s.DB.ExecContext(ctx, `INSERT INTO `+table+` (monitor_id, t, checks, successes, measured, violations,
			avg_dns_ms, avg_connect_ms, avg_tls_ms, avg_ttfb_ms, avg_download_ms, avg_total_ms,
			p95_total_ms, trim_mean_ms, min_total_ms, max_total_ms, avg_size_bytes, avg_proxy_ms)
		WITH x AS (
			SELECT c.monitor_id, date_bin($1::interval, c.checked_at, timestamptz '1970-01-01 00:00:00+00') AS t, c.success,
				(c.success OR c.total_ms > 0) AS measured,
				c.dns_ms, c.connect_ms, c.proxy_ms, c.tls_ms, c.ttfb_ms, c.download_ms, c.total_ms, c.size_bytes,
				m.max_dns_ms, m.max_connect_ms, m.max_tls_ms, m.max_ttfb_ms, m.max_download_ms, m.max_total_ms
			FROM checks c JOIN monitors m ON m.id = c.monitor_id
			WHERE c.checked_at >= $2 AND c.checked_at < $3
		), y AS (
			SELECT x.*, row_number() OVER (PARTITION BY monitor_id, t ORDER BY NOT measured, total_ms) AS rn,
				COUNT(*) FILTER (WHERE measured) OVER (PARTITION BY monitor_id, t) AS n_ok
			FROM x
		)
		SELECT monitor_id, t, COUNT(*), COUNT(*) FILTER (WHERE success), COUNT(*) FILTER (WHERE measured),
			COUNT(*) FILTER (WHERE success AND (
				dns_ms > max_dns_ms OR connect_ms + proxy_ms > max_connect_ms OR tls_ms > max_tls_ms OR
				ttfb_ms > max_ttfb_ms OR download_ms > max_download_ms OR total_ms > max_total_ms)),
			AVG(dns_ms) FILTER (WHERE measured), AVG(connect_ms) FILTER (WHERE measured),
			AVG(tls_ms) FILTER (WHERE measured), AVG(ttfb_ms) FILTER (WHERE measured),
			AVG(download_ms) FILTER (WHERE measured), AVG(total_ms) FILTER (WHERE measured),
			percentile_cont(0.95) WITHIN GROUP (ORDER BY total_ms) FILTER (WHERE measured),
			AVG(total_ms) FILTER (WHERE measured AND rn <= n_ok - floor(n_ok * 0.05)),
			MIN(total_ms) FILTER (WHERE measured), MAX(total_ms) FILTER (WHERE measured), AVG(size_bytes) FILTER (WHERE measured),
			AVG(proxy_ms) FILTER (WHERE measured)
		FROM y GROUP BY 1, 2
		ON CONFLICT (monitor_id, t) DO UPDATE SET checks = EXCLUDED.checks, successes = EXCLUDED.successes,
			measured = EXCLUDED.measured, violations = EXCLUDED.violations, avg_dns_ms = EXCLUDED.avg_dns_ms,
			avg_connect_ms = EXCLUDED.avg_connect_ms, avg_tls_ms = EXCLUDED.avg_tls_ms, avg_ttfb_ms = EXCLUDED.avg_ttfb_ms,
			avg_download_ms = EXCLUDED.avg_download_ms, avg_total_ms = EXCLUDED.avg_total_ms,
			p95_total_ms = EXCLUDED.p95_total_ms, trim_mean_ms = EXCLUDED.trim_mean_ms,
			min_total_ms = EXCLUDED.min_total_ms, max_total_ms = EXCLUDED.max_total_ms, avg_size_bytes = EXCLUDED.avg_size_bytes,
			avg_proxy_ms = EXCLUDED.avg_proxy_ms
			WHERE EXCLUDED.checks > `+table+`.checks`,
		fmt.Sprintf("%d seconds", int(step.Seconds())), from, to)
	return err
}

// PurgeRollups supprime les cumuls plus vieux que la conservation : tous ceux d'une heure si elle est à 0, aucun de jour
// si elle est à 0 (sans limite). Retourne le nombre de lignes supprimées.
func (s *Store) PurgeRollups(ctx context.Context, r model.Retention) (int64, error) {
	var n int64
	del := func(table string, days int) error {
		var res sql.Result
		var err error
		if days == 0 && table == hourlyTable {
			res, err = s.DB.ExecContext(ctx, `DELETE FROM `+table)
		} else if days > 0 {
			res, err = s.DB.ExecContext(ctx, `DELETE FROM `+table+` WHERE t < $1`, time.Now().AddDate(0, 0, -days))
		} else {
			return nil
		}
		if err != nil {
			return err
		}
		c, _ := res.RowsAffected()
		n += c
		return nil
	}
	if err := del(hourlyTable, r.HourlyDays); err != nil {
		return n, err
	}
	return n, del(dailyTable, r.DailyDays)
}

// RetentionUsage : ce que chaque niveau occupe (lignes et octets, index compris).
type RetentionUsage struct {
	Raw, Hourly, Daily      Tier
	OldestRaw, OldestHourly *time.Time
	OldestDaily             *time.Time
}

// Tier : le volume d'un niveau.
type Tier struct {
	Rows  int64 `json:"rows"`
	Bytes int64 `json:"bytes"`
}

// RetentionUsage mesure les trois niveaux. Le nombre de mesures brutes est une estimation de PostgreSQL quand la table
// dépasse 256 Mo (pas de comptage complet).
func (s *Store) RetentionUsage(ctx context.Context) (RetentionUsage, error) {
	var u RetentionUsage
	for _, t := range []struct {
		name string
		tier *Tier
		old  **time.Time
	}{{"checks", &u.Raw, &u.OldestRaw}, {hourlyTable, &u.Hourly, &u.OldestHourly}, {dailyTable, &u.Daily, &u.OldestDaily}} {
		oldest := `SELECT min(t) FROM ` + t.name
		if t.name == "checks" {
			oldest = oldestCheckSQL
		}
		// Toutes les partitions de checks, ou la table elle-même (pg_partition_tree ne dit rien d'une table ordinaire).
		if err := s.DB.QueryRowContext(ctx, `SELECT COALESCE(sum(pg_total_relation_size(m.relid)), 0)::bigint,
			COALESCE(sum(GREATEST(c.reltuples, 0)), 0)::bigint
			FROM (SELECT oid AS relid FROM pg_class WHERE oid = $1::regclass AND relkind <> 'p'
				UNION ALL SELECT relid FROM pg_partition_tree($1::regclass) WHERE isleaf) m
			JOIN pg_class c ON c.oid = m.relid`, t.name).
			Scan(&t.tier.Bytes, &t.tier.Rows); err != nil {
			return u, err
		}
		if t.tier.Bytes < 256<<20 {
			if err := s.DB.QueryRowContext(ctx, `SELECT count(*) FROM `+t.name).Scan(&t.tier.Rows); err != nil {
				return u, err
			}
		}
		var old sql.NullTime
		if err := s.DB.QueryRowContext(ctx, oldest).Scan(&old); err != nil {
			return u, err
		}
		if old.Valid {
			v := old.Time
			*t.old = &v
		}
	}
	return u, nil
}
