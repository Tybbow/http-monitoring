package httpapi

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"monitoring/internal/db"
	"monitoring/internal/mail"
)

// Réglages d'envoi des mails : choisis ici (mot de passe chiffré en base avec SECRETS_KEY), sinon ceux du .env.
// Le mot de passe n'est jamais renvoyé.

// mailCfg : les réglages d'envoi en vigueur. Si la lecture échoue (base, mot de passe chiffré avec une autre clé),
// l'envoi est désactivé plutôt que de repartir avec d'autres réglages sans le dire.
func (s *Server) mailCfg(ctx context.Context) mail.Config {
	cfg, _, err := s.store.MailConfig(ctx, s.mailEnv)
	if err != nil {
		slog.Error("réglages d'envoi des mails", "err", err)
		return mail.Config{Location: time.UTC}
	}
	return cfg
}

// mailSettings : GET /api/settings/mail.
func (s *Server) mailSettings(w http.ResponseWriter, r *http.Request) {
	cfg, fromDB, err := s.store.MailConfig(r.Context(), s.mailEnv)
	out := map[string]any{"secrets_key": s.store.Secrets != nil}
	if err != nil {
		slog.Error("réglages d'envoi des mails", "err", err)
		out["error"] = "Les réglages enregistrés sont illisibles (le mot de passe a été chiffré avec une autre SECRETS_KEY ?). Enregistrez-les de nouveau."
		cfg, fromDB = mail.Config{Location: time.UTC}, true
	}
	source := "env"
	if fromDB {
		source = "database"
	}
	out["configured"], out["source"] = cfg.Configured(), source
	out["host"], out["port"], out["user"] = cfg.Host, cfg.Port, cfg.User
	out["password_set"] = cfg.Password != ""
	out["from"] = cfg.Sender()
	out["public_url"], out["timezone"] = cfg.PublicURL, cfg.Location.String()
	writeJSON(w, http.StatusOK, out)
}

// keepPassword : un mot de passe laissé vide reste celui en vigueur (réglages enregistrés ou .env).
func (s *Server) keepPassword(ctx context.Context, in *db.MailInput) {
	if in.Password == "" && strings.TrimSpace(in.User) != "" {
		in.Password = s.mailCfg(ctx).Password
	}
}

// putMail : PUT /api/settings/mail.
func (s *Server) putMail(w http.ResponseWriter, r *http.Request) {
	var in db.MailInput
	if !decodeBody(w, r, &in) {
		return
	}
	s.keepPassword(r.Context(), &in)
	if err := s.store.SaveMail(r.Context(), in); err != nil {
		dbErr(w, err)
		return
	}
	s.mailSettings(w, r)
}

// deleteMail : DELETE /api/settings/mail : retour aux réglages du .env.
func (s *Server) deleteMail(w http.ResponseWriter, r *http.Request) {
	if err := s.store.ResetMail(r.Context()); err != nil {
		dbErr(w, err)
		return
	}
	s.mailSettings(w, r)
}

// testMail : POST /api/settings/mail/test {to, config?}. Avec config, essaie les réglages du formulaire sans les
// enregistrer.
func (s *Server) testMail(w http.ResponseWriter, r *http.Request) {
	var in struct {
		To     string        `json:"to"`
		Config *db.MailInput `json:"config"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	cfg := s.mailCfg(r.Context())
	if in.Config != nil {
		s.keepPassword(r.Context(), in.Config)
		var err error
		if cfg, err = mail.New(mail.Input(*in.Config)); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	if !cfg.Configured() {
		writeErr(w, http.StatusBadRequest, "l'envoi des mails n'est pas configuré : renseignez le serveur et l'expéditeur")
		return
	}
	to, err := mail.NormalizeAddress(in.To)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	body := fmt.Sprintf("Ce mail confirme que l'envoi fonctionne.\n\nServeur : %s, port %d\nExpéditeur : %s\nEnvoyé le %s\n",
		cfg.Host, cfg.Port, cfg.From, time.Now().In(cfg.Location).Format("02/01/2006 à 15:04:05"))
	if err := s.send(r.Context(), cfg, mail.Message{To: to, Subject: "Mail de test du monitoring", Body: body}, true); err != nil {
		status := http.StatusBadGateway
		if strings.HasPrefix(err.Error(), "un mail de test") || strings.HasPrefix(err.Error(), "trop de mails") {
			status = http.StatusBadRequest
		}
		writeErr(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "sent", "to": to})
}
