package db

import (
	"context"
	"fmt"
	"time"

	"monitoring/internal/model"
)

// RecentChecks retourne les n derniers checks de chaque monitor (ordre décroissant).
func (s *Store) RecentChecks(ctx context.Context, ids []int64, n int) (map[int64][]model.Check, error) {
	out := map[int64][]model.Check{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT c.id, c.monitor_id, c.checked_at, c.success, c.status_code,
		c.error, c.dns_ms, c.connect_ms, c.tls_ms, c.ttfb_ms, c.download_ms, c.total_ms, c.size_bytes, c.tls_expiry, c.ip, c.dns_server
		FROM unnest($1::bigint[]) AS mid
		CROSS JOIN LATERAL (SELECT * FROM checks WHERE monitor_id = mid ORDER BY checked_at DESC LIMIT $2) c
		ORDER BY c.monitor_id, c.checked_at DESC`, ids, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		c, err := scanCheck(rows)
		if err != nil {
			return nil, err
		}
		out[c.MonitorID] = append(out[c.MonitorID], c)
	}
	return out, rows.Err()
}

// Agg24h : uptime et p95 (checks réussis) sur 24 h.
type Agg24h struct {
	Uptime *float64
	P95    *float64
}

func (s *Store) Stats24h(ctx context.Context, ids []int64) (map[int64]Agg24h, error) {
	out := map[int64]Agg24h{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT monitor_id,
		100.0 * COUNT(*) FILTER (WHERE success) / COUNT(*),
		percentile_cont(0.95) WITHIN GROUP (ORDER BY total_ms) FILTER (WHERE success)
		FROM checks WHERE monitor_id = ANY($1) AND checked_at > now() - interval '24 hours'
		GROUP BY monitor_id`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var a Agg24h
		if err := rows.Scan(&id, &a.Uptime, &a.P95); err != nil {
			return nil, err
		}
		out[id] = a
	}
	return out, rows.Err()
}

// StatusSince retourne le premier check de la série en cours (réussite ou échec ininterrompu).
func (s *Store) StatusSince(ctx context.Context, monitorID int64, success bool) (*time.Time, error) {
	var t *time.Time
	err := s.DB.QueryRowContext(ctx, `SELECT MIN(checked_at) FROM checks WHERE monitor_id = $1
		AND checked_at > COALESCE((SELECT checked_at FROM checks WHERE monitor_id = $1 AND success <> $2
			ORDER BY checked_at DESC LIMIT 1), '-infinity')`, monitorID, success).Scan(&t)
	return t, err
}

// GroupBy choisit la clé d'agrégation des séries.
type GroupBy string

const (
	ByMonitor GroupBy = "c.monitor_id"
	ByDomain  GroupBy = "m.domain_id"
)

// Series agrège les checks par tranche de `step` entre from et to, pour chaque id
// (monitor ou domaine selon `by`). Les tranches sans check sont présentes avec Checks=0.
func (s *Store) Series(ctx context.Context, by GroupBy, ids []int64, from, to time.Time, step time.Duration) ([]model.Series, error) {
	if by != ByMonitor && by != ByDomain {
		return nil, fmt.Errorf("regroupement inconnu: %s", by)
	}
	from = from.Truncate(step) // aligne les tranches (et donc l'origine de date_bin)
	out := make([]model.Series, 0, len(ids))
	index := map[int64]int{}
	for _, id := range ids {
		index[id] = len(out)
		out = append(out, model.Series{ID: id, StepSeconds: int(step.Seconds()), Buckets: emptyBuckets(from, to, step)})
	}
	if len(ids) == 0 {
		return out, nil
	}
	// La tranche en cours n'est pas terminée : sans requête pour l'instant, elle n'est pas « sans données ».
	defer func() {
		for i := range out {
			b := out[i].Buckets
			if n := len(b); n > 0 && b[n-1].Checks == 0 && b[n-1].T.Add(step).After(to) {
				out[i].Buckets = b[:n-1]
			}
		}
	}()

	key := string(by)
	// x : checks de la période avec leur tranche ; y : rang des checks « mesurés » dans leur tranche
	// (du plus rapide au plus lent), pour la moyenne tronquée (on écarte floor(5 %) des plus lents).
	// « Mesuré » : réussi, ou en échec avec une durée relevée (503, 403, délai dépassé pendant le DNS…) : le graphique
	// montre ce qui s'est passé, comme le mode « données brutes ». Seul un échec sans aucune durée (erreur avant la
	// première mesure) reste hors des moyennes.
	rows, err := s.DB.QueryContext(ctx, `WITH x AS (
			SELECT `+key+` AS gid, date_bin($2::interval, c.checked_at, $3::timestamptz) AS t, c.success,
				(c.success OR c.total_ms > 0) AS measured,
				c.dns_ms, c.connect_ms, c.tls_ms, c.ttfb_ms, c.download_ms, c.total_ms, c.size_bytes,
				m.max_dns_ms, m.max_connect_ms, m.max_tls_ms, m.max_ttfb_ms, m.max_download_ms, m.max_total_ms
			FROM checks c JOIN monitors m ON m.id = c.monitor_id
			WHERE `+key+` = ANY($1) AND c.checked_at >= $3 AND c.checked_at < $4
		), y AS (
			SELECT x.*, row_number() OVER (PARTITION BY gid, t ORDER BY NOT measured, total_ms) AS rn,
				COUNT(*) FILTER (WHERE measured) OVER (PARTITION BY gid, t) AS n_ok
			FROM x
		)
		SELECT gid, t,
		COUNT(*), COUNT(*) FILTER (WHERE success),
		COUNT(*) FILTER (WHERE success AND (
			dns_ms > max_dns_ms OR connect_ms > max_connect_ms OR tls_ms > max_tls_ms OR
			ttfb_ms > max_ttfb_ms OR download_ms > max_download_ms OR total_ms > max_total_ms)),
		AVG(dns_ms) FILTER (WHERE measured), AVG(connect_ms) FILTER (WHERE measured),
		AVG(tls_ms) FILTER (WHERE measured), AVG(ttfb_ms) FILTER (WHERE measured),
		AVG(download_ms) FILTER (WHERE measured), AVG(total_ms) FILTER (WHERE measured),
		percentile_cont(0.95) WITHIN GROUP (ORDER BY total_ms) FILTER (WHERE measured),
		AVG(total_ms) FILTER (WHERE measured AND rn <= n_ok - floor(n_ok * 0.05)),
		MIN(total_ms) FILTER (WHERE measured), MAX(total_ms) FILTER (WHERE measured), AVG(size_bytes) FILTER (WHERE measured)
		FROM y GROUP BY 1, 2`, ids, fmt.Sprintf("%d seconds", int(step.Seconds())), from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id int64
			b  model.Bucket
		)
		if err := rows.Scan(&id, &b.T, &b.Checks, &b.Successes, &b.Violations, &b.AvgDNSMs, &b.AvgConnect,
			&b.AvgTLSMs, &b.AvgTTFBMs, &b.AvgDownload, &b.AvgTotalMs, &b.P95TotalMs, &b.TrimMeanMs, &b.MinTotalMs, &b.MaxTotalMs, &b.AvgSize); err != nil {
			return nil, err
		}
		i, ok := index[id]
		if !ok {
			continue
		}
		pos := int(b.T.Sub(from) / step)
		if pos >= 0 && pos < len(out[i].Buckets) {
			out[i].Buckets[pos] = b
		}
	}
	return out, rows.Err()
}

func emptyBuckets(from, to time.Time, step time.Duration) []model.Bucket {
	var out []model.Bucket
	for t := from; t.Before(to); t = t.Add(step) {
		out = append(out, model.Bucket{T: t.UTC()})
	}
	return out
}

// ErrorGroups regroupe les échecs identiques d'un monitor depuis `since`.
func (s *Store) ErrorGroups(ctx context.Context, monitorID int64, from, to time.Time) ([]model.ErrorGroup, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT error, status_code, COUNT(*), MIN(checked_at), MAX(checked_at)
		FROM checks WHERE monitor_id = $1 AND NOT success AND checked_at >= $2 AND checked_at < $3
		GROUP BY error, status_code ORDER BY COUNT(*) DESC, MAX(checked_at) DESC LIMIT 50`, monitorID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.ErrorGroup{}
	for rows.Next() {
		var g model.ErrorGroup
		if err := rows.Scan(&g.Error, &g.StatusCode, &g.Count, &g.First, &g.Last); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}
