package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"monitoring/internal/model"
)

// ErrInvalid signale une donnée refusée (ex. canal inexistant) : erreur du client.
var ErrInvalid = errors.New("donnée invalide")

type querier interface {
	QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row
}

func upsertDomain(ctx context.Context, q querier, name string) (int64, error) {
	var id int64
	// DO UPDATE (no-op) pour que RETURNING renvoie l'id même si le domaine existe.
	err := q.QueryRowContext(ctx, `INSERT INTO domains(name) VALUES($1)
		ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id`, name).Scan(&id)
	return id, err
}

const deleteOrphanDomains = `DELETE FROM domains d WHERE NOT EXISTS (SELECT 1 FROM monitors m WHERE m.domain_id = d.id)`

// ---------- monitors ----------

func (s *Store) GetMonitor(ctx context.Context, id int64) (model.Monitor, error) {
	return scanMonitor(s.DB.QueryRowContext(ctx, `SELECT `+monitorCols+monitorFrom+` WHERE m.id=$1`, id))
}

// ListMonitors liste les monitors (domainID 0 = tous, enabled nil = tous).
func (s *Store) ListMonitors(ctx context.Context, domainID int64, enabled *bool) ([]model.Monitor, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+monitorCols+monitorFrom+`
		WHERE ($1::bigint = 0 OR m.domain_id = $1) AND ($2::boolean IS NULL OR m.enabled = $2)
		ORDER BY d.name, m.id`, domainID, enabled)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Monitor{}
	for rows.Next() {
		m, err := scanMonitor(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// UpdateMonitor remplace tous les champs modifiables d'un monitor.
func (s *Store) UpdateMonitor(ctx context.Context, m *model.Monitor) error {
	domain, err := DomainOf(m.URL)
	if err != nil {
		return err
	}
	headers := []byte("{}")
	if m.Headers != nil {
		headers, _ = json.Marshal(m.Headers)
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if m.DomainID, err = upsertDomain(ctx, tx, domain); err != nil {
		return err
	}
	m.Domain = domain
	err = tx.QueryRowContext(ctx, `UPDATE monitors SET
		domain_id=$2, name=$3, url=$4, method=$5, headers=$6, body=$7, interval_seconds=$8,
		timeout_seconds=$9, expected_status=$10, expected_body=$11, max_body_bytes=$12,
		follow_redirects=$13, enabled=$14, alert_enabled=$15, failure_threshold=$16,
		max_dns_ms=$17, max_connect_ms=$18, max_tls_ms=$19, max_ttfb_ms=$20,
		max_download_ms=$21, max_total_ms=$22, updated_at=now()
		WHERE id=$1 RETURNING updated_at`,
		m.ID, m.DomainID, m.Name, m.URL, m.Method, headers, m.Body, m.IntervalSeconds,
		m.TimeoutSeconds, m.ExpectedStatus, m.ExpectedBody, m.MaxBodyBytes,
		m.FollowRedirects, m.Enabled, m.AlertEnabled, m.FailureThreshold,
		m.MaxDNSMs, m.MaxConnectMs, m.MaxTLSMs, m.MaxTTFBMs, m.MaxDownloadMs, m.MaxTotalMs).Scan(&m.UpdatedAt)
	if err != nil {
		return err // sql.ErrNoRows si le monitor n'existe pas
	}
	if _, err := tx.ExecContext(ctx, deleteOrphanDomains); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) DeleteMonitor(ctx context.Context, id int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM monitors WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	if _, err := tx.ExecContext(ctx, deleteOrphanDomains); err != nil {
		return err
	}
	return tx.Commit()
}

// ---------- checks ----------

const checkCols = `id, monitor_id, checked_at, success, status_code, error, dns_ms, connect_ms,
	tls_ms, ttfb_ms, download_ms, total_ms, size_bytes, tls_expiry, ip, dns_server`

func scanCheck(sc interface{ Scan(...any) error }) (model.Check, error) {
	var c model.Check
	err := sc.Scan(&c.ID, &c.MonitorID, &c.CheckedAt, &c.Success, &c.StatusCode, &c.Error, &c.DNSMs,
		&c.ConnectMs, &c.TLSMs, &c.TTFBMs, &c.DownloadMs, &c.TotalMs, &c.SizeBytes, &c.TLSExpiry, &c.IP, &c.DNSServer)
	return c, err
}

// ListChecks : from inclusif, to et before exclusifs (pagination : before = checked_at du dernier reçu).
func (s *Store) ListChecks(ctx context.Context, monitorID int64, from, to, before *time.Time, limit int) ([]model.Check, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+checkCols+` FROM checks
		WHERE monitor_id=$1 AND ($2::timestamptz IS NULL OR checked_at >= $2)
		AND ($3::timestamptz IS NULL OR checked_at < $3)
		AND ($5::timestamptz IS NULL OR checked_at < $5)
		ORDER BY checked_at DESC LIMIT $4`, monitorID, from, to, limit, before)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Check{}
	for rows.Next() {
		c, err := scanCheck(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// MonitorStats agrège les checks de [from, to[.
func (s *Store) MonitorStats(ctx context.Context, monitorID int64, from, to time.Time) (model.Stats, error) {
	st := model.Stats{Since: from, Until: to}
	err := s.DB.QueryRowContext(ctx, `SELECT
		COUNT(*), COUNT(*) FILTER (WHERE success),
		AVG(dns_ms) FILTER (WHERE success), AVG(connect_ms) FILTER (WHERE success),
		AVG(tls_ms) FILTER (WHERE success), AVG(ttfb_ms) FILTER (WHERE success),
		AVG(download_ms) FILTER (WHERE success), AVG(total_ms) FILTER (WHERE success),
		MIN(total_ms) FILTER (WHERE success),
		percentile_cont(0.5)  WITHIN GROUP (ORDER BY total_ms) FILTER (WHERE success),
		percentile_cont(0.95) WITHIN GROUP (ORDER BY total_ms) FILTER (WHERE success),
		percentile_cont(0.99) WITHIN GROUP (ORDER BY total_ms) FILTER (WHERE success),
		MAX(total_ms) FILTER (WHERE success), AVG(size_bytes) FILTER (WHERE success)
		FROM checks WHERE monitor_id=$1 AND checked_at >= $2 AND checked_at < $3`, monitorID, from, to).Scan(
		&st.Checks, &st.Successes, &st.AvgDNSMs, &st.AvgConnectMs, &st.AvgTLSMs, &st.AvgTTFBMs,
		&st.AvgDownload, &st.AvgTotalMs, &st.MinTotalMs, &st.P50TotalMs, &st.P95TotalMs, &st.P99TotalMs,
		&st.MaxTotalMs, &st.AvgSizeBytes)
	if err != nil {
		return st, err
	}
	if st.Checks > 0 {
		u := 100 * float64(st.Successes) / float64(st.Checks)
		st.UptimePct = &u
	}
	// Moyenne tronquée : on écarte floor(5 %) des checks réussis les plus lents.
	err = s.DB.QueryRowContext(ctx, `SELECT AVG(total_ms) FROM (
			SELECT total_ms, row_number() OVER (ORDER BY total_ms) AS rn, COUNT(*) OVER () AS n
			FROM checks WHERE monitor_id=$1 AND checked_at >= $2 AND checked_at < $3 AND success) t
		WHERE rn <= n - floor(n * 0.05)`, monitorID, from, to).Scan(&st.TrimMeanMs)
	return st, err
}

// ---------- domains ----------

// uptimeCTE calcule la disponibilité 24 h de chaque URL (mu), puis de chaque domaine (dm) :
// home = moyenne des URL dont le chemin est « / » (la page d'accueil), urls = moyenne de toutes les URL.
// Chaque URL pèse autant, quelle que soit sa fréquence.
const uptimeCTE = `WITH mu AS (
		SELECT m.domain_id, m.url ~ '^https?://[^/?#]+/?([?#].*)?$' AS home,
			100.0 * COUNT(*) FILTER (WHERE ch.success) / COUNT(*) AS uptime
		FROM checks ch JOIN monitors m ON m.id = ch.monitor_id
		WHERE ch.checked_at > now() - interval '24 hours'
		GROUP BY m.id),
	dm AS (
		SELECT domain_id, AVG(uptime) FILTER (WHERE home) AS home, AVG(uptime) AS urls
		FROM mu GROUP BY domain_id)`

// hasHomeSQL : le domaine surveille au moins une page d'accueil (chemin « / »).
const hasHomeSQL = `EXISTS (SELECT 1 FROM monitors mh WHERE mh.domain_id = d.id AND mh.url ~ '^https?://[^/?#]+/?([?#].*)?$')`

// ListDomains retourne les domaines avec leurs agrégats SQL (id 0 = tous).
// Disponibilité du site = celle de sa page d'accueil ; sans page d'accueil surveillée, moyenne des URL.
// Les états (Status, Counts, TLSExpiry) sont complétés par l'API à partir des monitors.
func (s *Store) ListDomains(ctx context.Context, id int64) ([]model.DomainSummary, error) {
	rows, err := s.DB.QueryContext(ctx, uptimeCTE+`
		SELECT d.id, d.name, d.created_at,
		(SELECT COUNT(*) FROM monitors m WHERE m.domain_id = d.id),
		(SELECT COUNT(*) FROM incidents i JOIN monitors mi ON mi.id = i.monitor_id
			WHERE mi.domain_id = d.id AND i.resolved_at IS NULL),
		CASE WHEN `+hasHomeSQL+` THEN dm.home ELSE dm.urls END,
		CASE WHEN `+hasHomeSQL+` THEN 'home' ELSE 'urls' END,
		dm.urls, c.p95,
		CASE WHEN ic.data IS NULL THEN 0 ELSE extract(epoch FROM ic.updated_at)::bigint END
		FROM domains d
		LEFT JOIN dm ON dm.domain_id = d.id
		LEFT JOIN domain_icons ic ON ic.domain_id = d.id
		LEFT JOIN LATERAL (
			SELECT percentile_cont(0.95) WITHIN GROUP (ORDER BY ch.total_ms) FILTER (WHERE ch.success) AS p95
			FROM checks ch JOIN monitors mc ON mc.id = ch.monitor_id
			WHERE mc.domain_id = d.id AND ch.checked_at > now() - interval '24 hours') c ON true
		WHERE ($1::bigint = 0 OR d.id = $1)
		ORDER BY d.name`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.DomainSummary{}
	for rows.Next() {
		var d model.DomainSummary
		if err := rows.Scan(&d.ID, &d.Name, &d.CreatedAt, &d.Monitors, &d.OpenIncidents,
			&d.Uptime24h, &d.UptimeSource, &d.UptimeURLs24h, &d.P95Total24h, &d.IconV); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) GetDomain(ctx context.Context, id int64) (model.DomainSummary, error) {
	ds, err := s.ListDomains(ctx, id)
	if err != nil {
		return model.DomainSummary{}, err
	}
	if len(ds) == 0 {
		return model.DomainSummary{}, sql.ErrNoRows
	}
	return ds[0], nil
}

// ---------- incidents ----------

// ListIncidents : status "open", "resolved" ou "" (tous) ; 0 = pas de filtre.
// since et until (facultatifs) : incidents actifs pendant [since, until[, c'est-à-dire commencés avant until
// et encore ouverts ou résolus après since.
func (s *Store) ListIncidents(ctx context.Context, status string, monitorID, domainID int64, since, until *time.Time, limit int) ([]model.Incident, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT i.id, i.monitor_id, m.name, m.url, d.name,
		i.started_at, i.resolved_at, i.last_error, i.kind
		FROM incidents i JOIN monitors m ON m.id = i.monitor_id JOIN domains d ON d.id = m.domain_id
		WHERE ($1::text = '' OR ($1 = 'open' AND i.resolved_at IS NULL) OR ($1 = 'resolved' AND i.resolved_at IS NOT NULL))
		AND ($2::bigint = 0 OR i.monitor_id = $2) AND ($3::bigint = 0 OR m.domain_id = $3)
		AND ($5::timestamptz IS NULL OR i.resolved_at IS NULL OR i.resolved_at >= $5)
		AND ($6::timestamptz IS NULL OR i.started_at < $6)
		ORDER BY i.started_at DESC LIMIT $4`, status, monitorID, domainID, limit, since, until)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Incident{}
	for rows.Next() {
		var i model.Incident
		if err := rows.Scan(&i.ID, &i.MonitorID, &i.MonitorName, &i.URL, &i.Domain,
			&i.StartedAt, &i.ResolvedAt, &i.LastError, &i.Kind); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

// ---------- alertes ----------

func (s *Store) GetAlert(ctx context.Context, monitorID int64) (model.AlertSettings, error) {
	a := model.AlertSettings{ChannelIDs: []int64{}}
	err := s.DB.QueryRowContext(ctx, `SELECT alert_enabled, failure_threshold, max_dns_ms, max_connect_ms,
		max_tls_ms, max_ttfb_ms, max_download_ms, max_total_ms FROM monitors WHERE id=$1`, monitorID).Scan(
		&a.AlertEnabled, &a.FailureThreshold, &a.MaxDNSMs, &a.MaxConnectMs, &a.MaxTLSMs,
		&a.MaxTTFBMs, &a.MaxDownloadMs, &a.MaxTotalMs)
	if err != nil {
		return a, err
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT channel_id FROM monitor_channels WHERE monitor_id=$1 ORDER BY channel_id`, monitorID)
	if err != nil {
		return a, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return a, err
		}
		a.ChannelIDs = append(a.ChannelIDs, id)
	}
	return a, rows.Err()
}

// SetAlert remplace les réglages d'alerte et la liste des canaux d'un monitor.
func (s *Store) SetAlert(ctx context.Context, monitorID int64, a model.AlertSettings) error {
	ids := dedupe(a.ChannelIDs)
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// bump updated_at : le checker relit ainsi la configuration.
	res, err := tx.ExecContext(ctx, `UPDATE monitors SET alert_enabled=$2, failure_threshold=$3,
		max_dns_ms=$4, max_connect_ms=$5, max_tls_ms=$6, max_ttfb_ms=$7, max_download_ms=$8,
		max_total_ms=$9, updated_at=now() WHERE id=$1`, monitorID, a.AlertEnabled, a.FailureThreshold,
		a.MaxDNSMs, a.MaxConnectMs, a.MaxTLSMs, a.MaxTTFBMs, a.MaxDownloadMs, a.MaxTotalMs)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	if len(ids) > 0 {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM notification_channels WHERE id = ANY($1)`, ids).Scan(&n); err != nil {
			return err
		}
		if n != len(ids) {
			return fmt.Errorf("%w: canal de notification inexistant", ErrInvalid)
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM monitor_channels WHERE monitor_id=$1`, monitorID); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `INSERT INTO monitor_channels(monitor_id, channel_id) VALUES($1,$2)`, monitorID, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func dedupe(in []int64) []int64 {
	seen := map[int64]bool{}
	out := []int64{}
	for _, v := range in {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// ---------- canaux de notification ----------

func (s *Store) ListChannels(ctx context.Context) ([]model.Channel, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, name, type, config, enabled, created_at FROM notification_channels ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Channel{}
	for rows.Next() {
		var c model.Channel
		var cfg []byte
		if err := rows.Scan(&c.ID, &c.Name, &c.Type, &cfg, &c.Enabled, &c.CreatedAt); err != nil {
			return nil, err
		}
		c.Config = cfg
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) CreateChannel(ctx context.Context, c *model.Channel) error {
	if len(c.Config) == 0 {
		c.Config = json.RawMessage("{}")
	}
	return s.DB.QueryRowContext(ctx, `INSERT INTO notification_channels(name, type, config, enabled)
		VALUES($1,$2,$3,$4) RETURNING id, created_at`, c.Name, c.Type, []byte(c.Config), c.Enabled).Scan(&c.ID, &c.CreatedAt)
}

func (s *Store) DeleteChannel(ctx context.Context, id int64) error {
	res, err := s.DB.ExecContext(ctx, `DELETE FROM notification_channels WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// ---------- vue d'ensemble ----------

// OverviewCounts retourne le nombre de domaines, d'incidents ouverts et la disponibilité 24 h :
// moyenne des disponibilités des sites (chaque domaine pèse autant).
func (s *Store) OverviewCounts(ctx context.Context) (domains, openIncidents int, uptime24h *float64, err error) {
	err = s.DB.QueryRowContext(ctx, uptimeCTE+`
		SELECT
		(SELECT COUNT(*) FROM domains),
		(SELECT COUNT(*) FROM incidents WHERE resolved_at IS NULL),
		(SELECT AVG(CASE WHEN `+hasHomeSQL+` THEN dm.home ELSE dm.urls END) FROM domains d JOIN dm ON dm.domain_id = d.id)`).
		Scan(&domains, &openIncidents, &uptime24h)
	return
}

// EachCheck appelle fn pour chaque check de [from, to[, du plus ancien au plus récent.
// Les lignes sont lues au fil de l'eau : aucune limite, et peu de mémoire quelle que soit la période.
func (s *Store) EachCheck(ctx context.Context, monitorID int64, from, to time.Time, fn func(model.Check) error) error {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+checkCols+` FROM checks
		WHERE monitor_id=$1 AND checked_at >= $2 AND checked_at < $3 ORDER BY checked_at`, monitorID, from, to)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		c, err := scanCheck(rows)
		if err != nil {
			return err
		}
		if err := fn(c); err != nil {
			return err
		}
	}
	return rows.Err()
}
