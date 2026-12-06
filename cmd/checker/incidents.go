package main

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"monitoring/internal/model"
)

var phaseNames = map[string]string{
	"dns": "DNS", "connect": "Connexion", "tls": "TLS", "ttfb": "TTFB", "download": "Download", "total": "Total",
}

// trackIncident ouvre ou ferme l'incident du monitor après chaque check.
//   - panne ("down")   : N échecs consécutifs ; fermée au premier succès ;
//   - lenteur ("slow") : N checks réussis consécutifs au-delà d'un seuil ; fermée au premier check normal.
//
// N est le « failure_threshold » du monitor. Un monitor dont les alertes sont désactivées n'a pas d'incident.
func (s *Scheduler) trackIncident(ctx context.Context, m model.Monitor, c model.Check) {
	open, err := s.store.OpenIncident(ctx, m.ID)
	if err != nil {
		slog.Error("lecture de l'incident", "monitor", m.Name, "err", err)
		return
	}
	violations := m.Violations(c)
	slow := c.Success && len(violations) > 0

	if !m.AlertEnabled {
		if open != nil {
			s.closeIncident(ctx, m, open, c)
		}
		return
	}

	switch {
	case open == nil:
		n := max(1, m.FailureThreshold)
		recent, err := s.store.RecentChecks(ctx, []model.ID{m.ID}, n)
		if err != nil {
			slog.Error("lecture des derniers checks", "monitor", m.Name, "err", err)
			return
		}
		checks := recent[m.ID]
		if len(checks) < n {
			return
		}
		allFail, allSlow := true, true
		for _, x := range checks {
			allFail = allFail && !x.Success
			allSlow = allSlow && x.Success && len(m.Violations(x)) > 0
		}
		since := checks[len(checks)-1].CheckedAt // premier check de la série
		switch {
		case allFail:
			s.openIncident(ctx, m, "down", c.Error, since)
		case allSlow:
			s.openIncident(ctx, m, "slow", slowMessage(violations), since)
		}
	case open.Kind == "down":
		if c.Success {
			s.closeIncident(ctx, m, open, c)
		} else if c.Error != open.LastError {
			_ = s.store.UpdateIncidentError(ctx, open.ID, c.Error)
		}
	default: // slow
		if !slow {
			s.closeIncident(ctx, m, open, c)
		} else if msg := slowMessage(violations); msg != open.LastError {
			_ = s.store.UpdateIncidentError(ctx, open.ID, msg)
		}
	}
}

func (s *Scheduler) openIncident(ctx context.Context, m model.Monitor, kind, msg string, since time.Time) {
	if err := s.store.StartIncident(ctx, m.ID, kind, msg, since); err != nil {
		slog.Error("ouverture de l'incident", "monitor", m.Name, "err", err)
		return
	}
	slog.Warn("incident ouvert", "monitor", m.Name, "type", kind, "détail", msg)
}

func (s *Scheduler) closeIncident(ctx context.Context, m model.Monitor, i *model.Incident, c model.Check) {
	if err := s.store.ResolveIncident(ctx, i.ID, c.CheckedAt); err != nil {
		slog.Error("fermeture de l'incident", "monitor", m.Name, "err", err)
		return
	}
	slog.Info("incident résolu", "monitor", m.Name, "type", i.Kind)
}

func slowMessage(violations []string) string {
	names := make([]string, len(violations))
	for i, v := range violations {
		names[i] = phaseNames[v]
	}
	return "Au-delà du seuil : " + strings.Join(names, ", ")
}
