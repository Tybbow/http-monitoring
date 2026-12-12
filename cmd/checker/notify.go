package main

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"
	"time"

	"monitoring/internal/db"
	"monitoring/internal/mail"
	"monitoring/internal/model"
)

// Mails d'alerte. Toutes les 30 s, les incidents de panne ouverts ou fermés depuis le passage précédent partent en
// un seul mail par abonné, regroupés par domaine : trois URL d'un domaine tombées ensemble font un mail, pas trois.
// Les lenteurs n'envoient rien. L'état « traité » est gardé dans la table incidents : un serveur SMTP indisponible
// retarde les mails sans les perdre (nouvel essai de plus en plus espacé, jusqu'à 15 min).
const (
	notifyEvery = 30 * time.Second
	// Panne générale : au moins massDomains domaines tombés en même temps, et au moins la moitié des domaines suivis.
	// C'est alors presque toujours le réseau de la surveillance, pas les sites : le mail le dit.
	massDomains = 5
)

// notifyLoop relit les réglages d'envoi à chaque tour : un changement fait dans l'administration s'applique sans
// relancer le checker. env : les réglages du .env, utilisés tant que rien n'est enregistré dans l'administration.
func notifyLoop(ctx context.Context, store *db.Store, env mail.Config) {
	t := time.NewTicker(notifyEvery)
	defer t.Stop()
	skip, failures := 0, 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if skip > 0 {
			skip--
			continue
		}
		cfg, _, err := store.MailConfig(ctx, env)
		if err == nil {
			err = notifyOnce(ctx, store, cfg)
		}
		if err == nil {
			err = notifyGroups(ctx, store, cfg)
		}
		if err != nil {
			failures++
			skip = min(1<<min(failures-1, 5), 30) - 1 // attente : 30 s, 1 min, 2 min, 4 min, 8 min, puis 15 min
			slog.Error("mails d'alerte", "err", err, "prochain essai dans", time.Duration(skip+1)*notifyEvery)
			continue
		}
		failures = 0
	}
}

// notifyOnce traite les incidents et les alertes de certificat en attente. Une erreur signifie « rien n'est parti,
// réessayer plus tard ».
func notifyOnce(ctx context.Context, store *db.Store, cfg mail.Config) error {
	notices, err := store.PendingNotices(ctx)
	if err != nil {
		return err
	}
	certs, err := store.PendingCertAlerts(ctx)
	if err != nil || (len(notices) == 0 && len(certs) == 0) {
		return err
	}
	var silent, all []model.ID // traités sans mail ; tous
	var opens, resolves []db.Notice
	for _, n := range notices {
		all = append(all, n.IncidentID)
		switch {
		case n.Kind == "down" && !n.AlertDown, n.Kind == "slow" && !n.AlertSlow: // alertes de ce genre désactivées sur l'URL
			silent = append(silent, n.IncidentID)
		case n.OpenPending && n.ResolvedAt != nil: // ouverte et refermée entre deux passages : rien à annoncer
			silent = append(silent, n.IncidentID)
		case n.OpenPending:
			opens = append(opens, n)
		case n.ResolvePending:
			resolves = append(resolves, n)
		}
	}
	certIDs := make([]model.ID, len(certs))
	for i, c := range certs {
		certIDs[i] = c.ID
	}
	certs = dedupeCerts(certs)
	if err := store.MarkNotified(ctx, silent); err != nil {
		return err
	}
	if len(opens) == 0 && len(resolves) == 0 && len(certs) == 0 {
		return nil
	}
	if !cfg.Configured() { // envoi désactivé : on ne garde rien en attente (pas d'avalanche le jour où il sera configuré)
		if err := store.MarkCertNotified(ctx, certIDs); err != nil {
			return err
		}
		return store.MarkNotified(ctx, all)
	}

	subs, err := store.ConfirmedSubscribers(ctx)
	if err != nil {
		return err
	}
	active, err := store.ActiveDomains(ctx)
	if err != nil {
		return err
	}
	down, ids := downDomains(opens)
	mass := len(down) >= massDomains && 2*len(down) >= active
	last, err := store.RecentChecks(ctx, ids, 1)
	if err != nil {
		return err
	}

	sent, failed, retry := 0, 0, false
	var lastErr error
	for _, sub := range subs {
		o, r, c := forSubscriber(sub, opens), forSubscriber(sub, resolves), certsForSubscriber(sub, certs)
		if len(o) == 0 && len(r) == 0 && len(c) == 0 {
			continue
		}
		msg := composeAlert(cfg, sub, o, r, c, last, mass, len(down), active)
		if err := cfg.Send(ctx, msg); err != nil {
			failed++
			lastErr = err
			retry = retry || !mail.Permanent(err)
			slog.Error("mail d'alerte non envoyé", "à", sub.Email, "err", err)
			continue
		}
		sent++
	}
	// Tout a échoué pour une raison passagère (serveur injoignable, mot de passe…) : on garde tout pour plus tard.
	// Un échec partiel n'est pas rejoué, sinon ceux qui ont reçu le mail le recevraient deux fois.
	if sent == 0 && retry {
		return lastErr
	}
	slog.Info("mails d'alerte", "ouvertures", len(opens), "rétablies", len(resolves), "certificats", len(certs), "envoyés", sent, "échecs", failed)
	if err := store.MarkCertNotified(ctx, certIDs); err != nil {
		return err
	}
	return store.MarkNotified(ctx, all)
}

// downDomains : les domaines en panne parmi les ouvertures (les lenteurs ne comptent pas pour une panne générale) et
// les URL concernées (pour leurs dernières mesures).
func downDomains(opens []db.Notice) (map[model.ID]bool, []model.ID) {
	down := map[model.ID]bool{}
	ids := make([]model.ID, 0, len(opens))
	for _, n := range opens {
		if n.Kind == "down" {
			down[n.DomainID] = true
		}
		ids = append(ids, n.MonitorID)
	}
	return down, ids
}

func forSubscriber(sub model.Subscriber, notices []db.Notice) []db.Notice {
	if sub.AllDomains {
		return notices
	}
	var out []db.Notice
	for _, n := range notices {
		if slices.ContainsFunc(sub.Domains, func(d model.DomainRef) bool { return d.ID == n.DomainID }) {
			out = append(out, n)
		}
	}
	return out
}

func certsForSubscriber(sub model.Subscriber, certs []db.CertNotice) []db.CertNotice {
	if sub.AllDomains {
		return certs
	}
	var out []db.CertNotice
	for _, c := range certs {
		if slices.ContainsFunc(sub.Domains, func(d model.DomainRef) bool { return d.ID == c.DomainID }) {
			out = append(out, c)
		}
	}
	return out
}

// composeAlert écrit le mail d'un abonné : pannes, lenteurs, certificats, puis retours à la normale, regroupés par domaine.
func composeAlert(cfg mail.Config, sub model.Subscriber, opens, resolves []db.Notice, certs []db.CertNotice,
	last map[model.ID][]model.Check, mass bool, downDomains, active int) mail.Message {
	var b strings.Builder
	b.WriteString(alertBody(cfg, opens, resolves, certs, last, mass, downDomains, active))
	b.WriteString("-- \n")
	if sub.AllDomains {
		b.WriteString("Vous recevez ce mail car vous êtes abonné aux alertes de tous les domaines.\n")
	} else {
		names := make([]string, len(sub.Domains))
		for i, d := range sub.Domains {
			names[i] = d.Name
		}
		fmt.Fprintf(&b, "Vous recevez ce mail car vous êtes abonné aux alertes de : %s.\n", strings.Join(names, ", "))
	}
	msg := mail.Message{To: sub.Email, Subject: alertSubject(opens, resolves, certs, mass, downDomains), Body: b.String()}
	if cfg.PublicURL != "" {
		msg.Unsubscribe = cfg.Link("/abonnement?jeton=" + sub.Token)
		fmt.Fprintf(&b, "Gérer ou arrêter ces alertes : %s\n", msg.Unsubscribe)
		msg.Body = b.String()
	}
	return msg
}

// alertBody : le texte d'une alerte, commun aux mails et aux canaux (Slack, Telegram…) : pannes, lenteurs, certificats
// puis retours à la normale, regroupés par domaine.
func alertBody(cfg mail.Config, opens, resolves []db.Notice, certs []db.CertNotice, last map[model.ID][]model.Check,
	mass bool, downDomains, active int) string {
	now := time.Now().In(cfg.Location)
	var b strings.Builder
	if mass {
		fmt.Fprintf(&b, "Panne générale probable : %d domaines sur %d sont tombés en panne en même temps.\n", downDomains, active)
		b.WriteString("Une coupure aussi large vient en général du réseau de la surveillance (connexion, DNS…) plutôt que des sites eux-mêmes.\n\n")
	}
	detail := func(id model.ID) {
		if cfg.PublicURL != "" {
			fmt.Fprintf(&b, "  Détail : %s\n", cfg.Link("/monitors/"+id.String()))
		}
	}
	lastCheck := func(n db.Notice) *model.Check {
		if cs := last[n.MonitorID]; len(cs) > 0 {
			return &cs[0]
		}
		return nil
	}
	downs, slows := splitKind(opens)
	downRes, slowRes := splitKind(resolves)

	for _, g := range byDomain(downs) {
		fmt.Fprintf(&b, "Panne : %s\n", g[0].Domain)
		for _, n := range g {
			fmt.Fprintf(&b, "\n  %s\n  %s\n", n.MonitorName, n.URL)
			fmt.Fprintf(&b, "  En panne depuis %s (%s de suite)\n", clock(n.StartedAt, now, cfg.Location),
				plural(max(1, n.FailureThreshold), "échec", "échecs"))
			c := lastCheck(n)
			if cause := causeOf(n, c); cause != "" {
				fmt.Fprintf(&b, "  Cause : %s\n", cause)
			}
			if c != nil {
				if m := measures(*c); m != "" {
					fmt.Fprintf(&b, "  Mesures : %s\n", m)
				}
			}
			detail(n.MonitorID)
		}
		b.WriteString("\n")
	}
	for _, g := range byDomain(slows) {
		fmt.Fprintf(&b, "Lenteur : %s\n", g[0].Domain)
		for _, n := range g {
			fmt.Fprintf(&b, "\n  %s\n  %s\n", n.MonitorName, n.URL)
			fmt.Fprintf(&b, "  Lent depuis %s (%s de suite)\n", clock(n.StartedAt, now, cfg.Location),
				plural(max(1, n.FailureThreshold), "mesure", "mesures"))
			if n.LastError != "" {
				fmt.Fprintf(&b, "  Cause : %s\n", n.LastError)
			}
			if c := lastCheck(n); c != nil {
				if m := measures(*c); m != "" {
					fmt.Fprintf(&b, "  Mesures : %s\n", m)
				}
			}
			detail(n.MonitorID)
		}
		b.WriteString("\n")
	}
	certsOnly, names := splitExpiry(certs)
	for _, g := range certsByDomain(certsOnly) {
		fmt.Fprintf(&b, "Certificat : %s\n", g[0].Domain)
		for _, c := range g {
			fmt.Fprintf(&b, "\n  %s\n  %s\n", c.MonitorName, c.URL)
			fmt.Fprintf(&b, "  %s\n", certLine(c, now))
			detail(c.MonitorID)
		}
		b.WriteString("\n")
	}
	for _, c := range names {
		fmt.Fprintf(&b, "Nom de domaine : %s\n  %s\n\n", c.Domain, certLine(c, now))
	}
	for _, g := range byDomain(downRes) {
		fmt.Fprintf(&b, "Rétabli : %s\n", g[0].Domain)
		for _, n := range g {
			fmt.Fprintf(&b, "\n  %s\n  %s\n", n.MonitorName, n.URL)
			if n.ResolvedAt != nil {
				fmt.Fprintf(&b, "  De nouveau en ligne à %s, après %s de panne (depuis %s)\n", clock(*n.ResolvedAt, now, cfg.Location),
					duration(n.ResolvedAt.Sub(n.StartedAt)), clock(n.StartedAt, now, cfg.Location))
			}
			detail(n.MonitorID)
		}
		b.WriteString("\n")
	}
	for _, g := range byDomain(slowRes) {
		fmt.Fprintf(&b, "Temps de réponse normal : %s\n", g[0].Domain)
		for _, n := range g {
			fmt.Fprintf(&b, "\n  %s\n  %s\n", n.MonitorName, n.URL)
			if n.ResolvedAt != nil {
				fmt.Fprintf(&b, "  Revenu à la normale à %s, après %s de lenteur (depuis %s)\n", clock(*n.ResolvedAt, now, cfg.Location),
					duration(n.ResolvedAt.Sub(n.StartedAt)), clock(n.StartedAt, now, cfg.Location))
			}
			detail(n.MonitorID)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// dedupeCerts garde une alerte par URL (certificat) ou par domaine (nom de domaine), la plus urgente : un certificat tombé en
// orange puis en rouge entre deux passages ne fait qu'une ligne.
func dedupeCerts(cs []db.CertNotice) []db.CertNotice {
	type key struct {
		kind string
		id   model.ID
	}
	best := map[key]int{}
	var out []db.CertNotice
	for _, c := range cs {
		k := key{c.Kind, c.MonitorID}
		if c.Kind == "domain" {
			k.id = c.DomainID
		}
		i, seen := best[k]
		switch {
		case !seen:
			best[k] = len(out)
			out = append(out, c)
		case c.Level == "crit" || out[i].Level != "crit":
			out[i] = c
		}
	}
	return out
}

// splitExpiry sépare les alertes de certificat de celles de nom de domaine.
func splitExpiry(cs []db.CertNotice) (certs, names []db.CertNotice) {
	for _, c := range cs {
		if c.Kind == "domain" {
			names = append(names, c)
		} else {
			certs = append(certs, c)
		}
	}
	return certs, names
}

// splitKind sépare les pannes des lenteurs.
func splitKind(ns []db.Notice) (downs, slows []db.Notice) {
	for _, n := range ns {
		if n.Kind == "slow" {
			slows = append(slows, n)
		} else {
			downs = append(downs, n)
		}
	}
	return downs, slows
}

// certByDomain regroupe les alertes de certificat par domaine (elles arrivent triées par domaine).
func certsByDomain(cs []db.CertNotice) [][]db.CertNotice {
	var out [][]db.CertNotice
	for _, c := range cs {
		if len(out) > 0 && out[len(out)-1][0].DomainID == c.DomainID {
			out[len(out)-1] = append(out[len(out)-1], c)
			continue
		}
		out = append(out, []db.CertNotice{c})
	}
	return out
}

// certLine : « Expire le 12/01/2027, dans 5 jours : urgent » (rouge) ou « : à renouveler » (orange).
func certLine(c db.CertNotice, now time.Time) string {
	days := int(math.Ceil(c.NotAfter.Sub(now).Hours() / 24))
	left := plural(max(days, 0), "jour", "jours")
	if days <= 0 {
		left = "aujourd'hui ou déjà expiré"
	} else {
		left = "dans " + left
	}
	verdict := "à renouveler"
	if c.Level == "crit" {
		verdict = "urgent"
	}
	return fmt.Sprintf("Expire le %s, %s : %s", c.NotAfter.In(now.Location()).Format("02/01/2006"), left, verdict)
}

// causeOf : la dernière erreur de l'incident, et l'étape où la requête s'est arrêtée quand elle est restée sans réponse.
func causeOf(n db.Notice, c *model.Check) string {
	cause := n.LastError
	if c != nil {
		if p := stalled(*c); p != "" {
			cause += ", bloqué à l'étape " + p
		}
	}
	return cause
}

func alertSubject(opens, resolves []db.Notice, certs []db.CertNotice, mass bool, downDomains int) string {
	if mass {
		return fmt.Sprintf("Panne générale probable : %d domaines en panne", downDomains)
	}
	downs, slows := splitKind(opens)
	downRes, slowRes := splitKind(resolves)
	var parts []string
	add := func(label, what string) {
		if what == "" {
			return
		}
		if len(parts) > 0 {
			label = strings.ToLower(label[:1]) + label[1:]
		}
		parts = append(parts, label+" : "+what)
	}
	if len(downs) > 0 {
		add("Panne", domainsLabel(downs))
	}
	if len(slows) > 0 {
		add("Lenteur", domainsLabel(slows))
	}
	certsOnly, names := splitExpiry(certs)
	if len(certsOnly) > 0 {
		add("Certificat", certsLabel(certsOnly))
	}
	if len(names) > 0 {
		add("Nom de domaine", certsLabel(names))
	}
	if len(downRes) > 0 {
		add("Rétabli", domainsLabel(downRes))
	}
	if len(slowRes) > 0 {
		add("Temps de réponse normal", domainsLabel(slowRes))
	}
	return strings.Join(parts, " - ")
}

// certsLabel : les domaines dont un certificat expire, comme domainsLabel.
func certsLabel(cs []db.CertNotice) string {
	ns := make([]db.Notice, len(cs))
	for i, c := range cs {
		ns[i] = db.Notice{DomainID: c.DomainID, Domain: c.Domain}
	}
	return domainsLabel(ns)
}

// domainsLabel : « example.com », « example.com (2 URL) » ou « 3 domaines (a.com, b.com, c.com) ».
func domainsLabel(ns []db.Notice) string {
	g := byDomain(ns)
	if len(g) == 1 {
		if len(g[0]) > 1 {
			return fmt.Sprintf("%s (%d URL)", g[0][0].Domain, len(g[0]))
		}
		return g[0][0].Domain
	}
	names := make([]string, 0, 3)
	for i, x := range g {
		if i == 3 {
			names = append(names, "…")
			break
		}
		names = append(names, x[0].Domain)
	}
	return fmt.Sprintf("%d domaines (%s)", len(g), strings.Join(names, ", "))
}

// byDomain regroupe les incidents par domaine (ils arrivent triés par domaine).
func byDomain(ns []db.Notice) [][]db.Notice {
	var out [][]db.Notice
	for _, n := range ns {
		if len(out) > 0 && out[len(out)-1][0].DomainID == n.DomainID {
			out[len(out)-1] = append(out[len(out)-1], n)
			continue
		}
		out = append(out, []db.Notice{n})
	}
	return out
}

var phaseOrder = []string{"dns", "connect", "tls", "ttfb", "download"}

func phaseValue(c model.Check, p string) float64 {
	switch p {
	case "dns":
		return c.DNSMs
	case "connect":
		return c.ConnectMs
	case "tls":
		return c.TLSMs
	case "ttfb":
		return c.TTFBMs
	default:
		return c.DownloadMs
	}
}

// stalled : pour une requête restée sans réponse, la phase où elle s'est arrêtée (comme « bloqué ici » dans l'interface).
func stalled(c model.Check) string {
	if c.StatusCode != 0 {
		return ""
	}
	last := ""
	for _, p := range phaseOrder {
		if phaseValue(c, p) > 0 {
			last = p
		}
	}
	return phaseNames[last]
}

// measures : la durée de chaque phase atteinte, « DNS 12 ms, Connexion 25 ms, TLS 10,0 s ».
func measures(c model.Check) string {
	var parts []string
	for _, p := range phaseOrder {
		if v := phaseValue(c, p); v > 0 {
			parts = append(parts, phaseNames[p]+" "+fmtMs(v))
		}
	}
	return strings.Join(parts, ", ")
}

func fmtMs(v float64) string {
	if v < 1000 {
		return fmt.Sprintf("%.0f ms", v)
	}
	return strings.Replace(fmt.Sprintf("%.1f s", v/1000), ".", ",", 1)
}

// clock : « 14:02 » aujourd'hui, « 28/11 14:02 » un autre jour.
func clock(t, now time.Time, loc *time.Location) string {
	t = t.In(loc)
	if t.Year() == now.Year() && t.YearDay() == now.YearDay() {
		return t.Format("15:04")
	}
	return t.Format("02/01 15:04")
}

// duration : « 45 s », « 12 min », « 2 h 05 », « 3 j 4 h ».
func duration(d time.Duration) string {
	s := int(d.Round(time.Second).Seconds())
	switch {
	case s < 60:
		return fmt.Sprintf("%d s", max(s, 0))
	case s < 3600:
		return fmt.Sprintf("%d min", s/60)
	case s < 86400:
		return fmt.Sprintf("%d h %02d", s/3600, s%3600/60)
	default:
		return fmt.Sprintf("%d j %d h", s/86400, s%86400/3600)
	}
}

func plural(n int, one, many string) string {
	if n > 1 {
		return fmt.Sprintf("%d %s", n, many)
	}
	return fmt.Sprintf("%d %s", n, one)
}
