package main

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"monitoring/internal/channel"
	"monitoring/internal/db"
	"monitoring/internal/mail"
	"monitoring/internal/model"
)

// Alertes vers les canaux (webhook, Slack, Discord, Teams, Telegram, ntfy). Toutes les 30 s, chaque canal actif reçoit
// ce qui lui manque : un seul message par passage, regroupé par domaine comme le mail. Ce que chaque canal a déjà reçu
// est noté par canal (channel_deliveries) : un canal en panne est retenté sans jamais recevoir deux fois le même message,
// et sans retarder les autres ni les mails.
const channelEvery = 30 * time.Second

// sender : l'envoi d'un message (channel.Send, remplacé dans les tests).
type sender func(ctx context.Context, kind string, cfg channel.Config, msg channel.Message) error

// retry : l'attente d'un canal qui vient d'échouer (30 s, 1 min, 2 min, 4 min, 8 min, puis 15 min).
type retry struct {
	failures int
	next     time.Time
}

func channelLoop(ctx context.Context, store *db.Store, cfg mail.Config) {
	t := time.NewTicker(channelEvery)
	defer t.Stop()
	wait := map[model.ID]*retry{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		channelsOnce(ctx, store, cfg, channel.Send, wait)
	}
}

func channelsOnce(ctx context.Context, store *db.Store, cfg mail.Config, send sender, wait map[model.ID]*retry) {
	jobs, err := store.EnabledChannels(ctx)
	if err != nil {
		slog.Error("lecture des canaux d'alerte", "err", err)
		return
	}
	now := time.Now()
	for _, job := range jobs {
		if w := wait[job.ID]; w != nil && now.Before(w.next) {
			continue
		}
		if err := deliver(ctx, store, cfg, job, send); err != nil {
			w := wait[job.ID]
			if w == nil {
				w = &retry{}
				wait[job.ID] = w
			}
			w.failures++
			w.next = now.Add(channelEvery * time.Duration(min(1<<min(w.failures-1, 5), 30)))
			slog.Error("canal d'alerte", "canal", job.Name, "type", job.Kind, "err", err, "prochain essai", w.next.Format("15:04:05"))
			continue
		}
		delete(wait, job.ID)
	}
}

// deliver envoie à un canal ce qu'il n'a pas encore reçu. Une erreur veut dire « rien n'a été noté, réessayer ».
func deliver(ctx context.Context, store *db.Store, cfg mail.Config, job db.ChannelJob, send sender) error {
	if job.ConfigErr != nil {
		err := errors.New("configuration illisible : SECRETS_KEY absente ou différente de celle d'origine")
		_ = store.SetChannelResult(ctx, job.ID, err)
		return err
	}
	notices, err := store.ChannelNotices(ctx, job.Channel)
	if err != nil || len(notices) == 0 {
		return err
	}
	var opens, resolves []db.Notice
	var silent []model.ID // ouverte et refermée avant d'avoir été annoncée : rien à dire
	for _, n := range notices {
		switch {
		case n.OpenPending && n.ResolvedAt != nil:
			silent = append(silent, n.IncidentID)
		case n.OpenPending:
			opens = append(opens, n)
		case n.ResolvePending:
			resolves = append(resolves, n)
		}
	}
	if err := store.RecordDeliveries(ctx, job.ID, silent, silent); err != nil {
		return err
	}
	if len(opens) == 0 && len(resolves) == 0 {
		return nil
	}

	active, err := store.ActiveDomains(ctx)
	if err != nil {
		return err
	}
	down := map[model.ID]bool{}
	ids := make([]model.ID, 0, len(opens))
	for _, n := range opens {
		down[n.DomainID] = true
		ids = append(ids, n.MonitorID)
	}
	last, err := store.RecentChecks(ctx, ids, 1)
	if err != nil {
		return err
	}
	mass := len(down) >= massDomains && 2*len(down) >= active
	msg := composeChannel(cfg, opens, resolves, last, mass, len(down), active)

	sendErr := send(ctx, job.Kind, job.Config, msg)
	_ = store.SetChannelResult(ctx, job.ID, sendErr)
	if sendErr != nil {
		return sendErr
	}
	slog.Info("canal d'alerte", "canal", job.Name, "type", job.Kind, "pannes", len(opens), "rétablies", len(resolves))
	return store.RecordDeliveries(ctx, job.ID, noticeIDs(opens), noticeIDs(resolves))
}

func noticeIDs(ns []db.Notice) []model.ID {
	out := make([]model.ID, len(ns))
	for i, n := range ns {
		out[i] = n.IncidentID
	}
	return out
}

// composeChannel écrit le message d'un canal : le même texte que le mail, et le détail structuré pour les webhooks.
func composeChannel(cfg mail.Config, opens, resolves []db.Notice, last map[model.ID][]model.Check, mass bool, downDomains, active int) channel.Message {
	msg := channel.Message{
		Status: "resolved", Title: alertSubject(opens, resolves, mass, downDomains), Mass: mass, SentAt: time.Now().UTC(),
		Text: strings.TrimSpace(alertBody(cfg, opens, resolves, last, mass, downDomains, active)),
	}
	if len(opens) > 0 {
		msg.Status = "down"
	}
	link := func(n db.Notice) string {
		if cfg.PublicURL == "" {
			return ""
		}
		return cfg.Link("/monitors/" + n.MonitorID.String())
	}
	for _, n := range opens {
		var c *model.Check
		if cs := last[n.MonitorID]; len(cs) > 0 {
			c = &cs[0]
		}
		msg.Alerts = append(msg.Alerts, channel.Alert{Event: "down", Domain: n.Domain, MonitorID: n.MonitorID.String(), Name: n.MonitorName,
			URL: n.URL, Cause: causeOf(n, c), StartedAt: n.StartedAt, Link: link(n)})
	}
	for _, n := range resolves {
		msg.Alerts = append(msg.Alerts, channel.Alert{Event: "resolved", Domain: n.Domain, MonitorID: n.MonitorID.String(), Name: n.MonitorName,
			URL: n.URL, StartedAt: n.StartedAt, ResolvedAt: n.ResolvedAt, Link: link(n)})
	}
	if len(msg.Alerts) > 0 {
		msg.Link = msg.Alerts[0].Link
	}
	return msg
}
