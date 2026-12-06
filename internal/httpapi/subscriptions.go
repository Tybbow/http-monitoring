package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"monitoring/internal/mail"
	"monitoring/internal/model"
)

// Alertes par mail : abonnement à un domaine (ou à tous), confirmé par un lien envoyé par mail ; désabonnement par
// le lien présent dans chaque mail. L'application n'a pas de comptes : le jeton des liens tient lieu d'identité.

const (
	reinviteAfter = 10 * time.Minute // pas plus d'un mail de confirmation par adresse dans ce délai
	mailsPerHour  = 30               // mails envoyés par l'API (confirmations, tests) : plafond contre les abus
	testEvery     = 20 * time.Second // mail de test : un à la fois
)

var tokenRe = regexp.MustCompile(`^[0-9a-f]{48}$`)

// mailBudget limite le nombre de mails que l'API envoie à la demande d'un visiteur : sans authentification,
// n'importe qui peut remplir le formulaire.
type mailBudget struct {
	mu       sync.Mutex
	sent     []time.Time
	lastTest time.Time
}

func (b *mailBudget) take(test bool) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	if test && now.Sub(b.lastTest) < testEvery {
		return errors.New("un mail de test vient de partir : patientez quelques secondes")
	}
	keep := b.sent[:0]
	for _, t := range b.sent {
		if now.Sub(t) < time.Hour {
			keep = append(keep, t)
		}
	}
	b.sent = keep
	if len(b.sent) >= mailsPerHour {
		return errors.New("trop de mails envoyés cette heure-ci : réessayez plus tard")
	}
	b.sent = append(b.sent, now)
	if test {
		b.lastTest = now
	}
	return nil
}

// mailReady : les abonnements ont besoin de l'envoi des mails et de l'adresse publique (liens des mails).
func (s *Server) mailReady(w http.ResponseWriter) bool {
	if !s.mail.Configured() || s.mail.PublicURL == "" {
		writeErr(w, http.StatusBadRequest, "les alertes par mail ne sont pas configurées sur ce serveur (SMTP_HOST, PUBLIC_URL)")
		return false
	}
	return true
}

func (s *Server) send(ctx context.Context, m mail.Message, test bool) error {
	if err := s.budget.take(test); err != nil {
		return err
	}
	if err := s.mail.Send(ctx, m); err != nil {
		slog.Error("envoi d'un mail", "à", m.To, "err", err)
		return errors.New("le mail n'a pas pu partir, réessayez plus tard")
	}
	return nil
}

// subscribe : POST /api/subscriptions {email, domain_id} ou {email, all: true}.
func (s *Server) subscribe(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string   `json:"email"`
		DomainID model.ID `json:"domain_id"`
		All      bool     `json:"all"`
	}
	if !decodeBody(w, r, &in) || !s.mailReady(w) {
		return
	}
	email, err := mail.NormalizeAddress(in.Email)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if !in.All && in.DomainID <= 0 {
		writeErr(w, http.StatusBadRequest, "domain_id ou all requis")
		return
	}
	res, err := s.store.Subscribe(r.Context(), email, in.DomainID, in.All, mail.Token())
	if err != nil {
		dbErr(w, err)
		return
	}
	sub, what := res.Subscriber, res.Domain
	if in.All {
		what = "tous les domaines"
	}
	link := s.mail.Link("/abonnement?jeton=" + sub.Token)

	switch {
	case !sub.Confirmed:
		// Adresse pas encore confirmée : un mail de confirmation, pas plus d'un toutes les 10 minutes.
		if !res.Created && time.Since(res.InvitedAt) < reinviteAfter {
			writeJSON(w, http.StatusOK, map[string]string{"status": "pending_recent", "email": email})
			return
		}
		body := fmt.Sprintf("Bonjour,\n\nQuelqu'un a demandé que cette adresse reçoive un mail à chaque panne de %s.\n\n"+
			"Pour la confirmer, ouvrez ce lien puis cliquez sur « Confirmer » :\n%s\n\n"+
			"Sans confirmation, vous ne recevrez rien. Si vous n'êtes pas à l'origine de cette demande, ignorez ce mail.\n", what, link)
		if err := s.send(r.Context(), mail.Message{To: email, Subject: "Confirmez vos alertes pour " + what, Body: body}, false); err != nil {
			writeErr(w, http.StatusBadGateway, err.Error())
			return
		}
		_ = s.store.MarkInvited(r.Context(), sub.ID)
		writeJSON(w, http.StatusOK, map[string]string{"status": "pending", "email": email})
	case !res.Added:
		writeJSON(w, http.StatusOK, map[string]string{"status": "already", "email": email})
	default:
		// Adresse déjà confirmée : l'abonnement est actif tout de suite ; un mail le signale (avec de quoi l'annuler).
		body := fmt.Sprintf("Bonjour,\n\nVous recevrez désormais un mail quand une URL de %s tombe en panne, puis quand elle est rétablie.\n\n"+
			"Gérer ou arrêter ces alertes :\n%s\n", what, link)
		_ = s.send(r.Context(), mail.Message{To: email, Subject: "Alertes activées pour " + what, Body: body, Unsubscribe: link}, false)
		writeJSON(w, http.StatusOK, map[string]string{"status": "subscribed", "email": email})
	}
}

// tokenOK vérifie la forme d'un jeton ; 404 sinon (même réponse qu'un jeton inconnu).
func tokenOK(w http.ResponseWriter, token string) bool {
	if !tokenRe.MatchString(token) {
		writeErr(w, http.StatusNotFound, "introuvable")
		return false
	}
	return true
}

// getSubscription : GET /api/subscription?token=… : l'adresse et ses domaines, pour la page des liens des mails.
func (s *Server) getSubscription(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if !tokenOK(w, token) {
		return
	}
	sub, err := s.store.SubscriberByToken(r.Context(), token)
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sub)
}

// confirmSubscription : POST /api/subscription/confirm {token}.
func (s *Server) confirmSubscription(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if !decodeBody(w, r, &in) || !tokenOK(w, in.Token) {
		return
	}
	if err := s.store.ConfirmSubscriber(r.Context(), in.Token); err != nil {
		dbErr(w, err)
		return
	}
	s.getSubscriptionByToken(w, r, in.Token)
}

// unsubscribe : POST /api/subscription/unsubscribe {token, domain_id} ; sans domain_id, tout est arrêté.
func (s *Server) unsubscribe(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token    string   `json:"token"`
		DomainID model.ID `json:"domain_id"`
	}
	if !decodeBody(w, r, &in) || !tokenOK(w, in.Token) {
		return
	}
	if err := s.store.Unsubscribe(r.Context(), in.Token, in.DomainID); err != nil {
		dbErr(w, err)
		return
	}
	s.getSubscriptionByToken(w, r, in.Token)
}

// getSubscriptionByToken renvoie l'abonné, ou {"gone": true} s'il n'existe plus (plus rien de suivi).
func (s *Server) getSubscriptionByToken(w http.ResponseWriter, r *http.Request, token string) {
	sub, err := s.store.SubscriberByToken(r.Context(), token)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusOK, map[string]bool{"gone": true})
		return
	}
	if err != nil {
		dbErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sub)
}

// ---------- page Paramètres ----------

// mailSettings : GET /api/settings/mail : l'état de l'envoi, sans le mot de passe.
func (s *Server) mailSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"configured": s.mail.Configured(),
		"host":       s.mail.Host,
		"port":       s.mail.Port,
		"from":       s.mail.From,
		"from_name":  s.mail.FromName,
		"user_set":   s.mail.User != "",
		"public_url": s.mail.PublicURL,
		"timezone":   s.mail.Location.String(),
	})
}

// testMail : POST /api/settings/mail/test {to}.
func (s *Server) testMail(w http.ResponseWriter, r *http.Request) {
	var in struct {
		To string `json:"to"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if !s.mail.Configured() {
		writeErr(w, http.StatusBadRequest, "l'envoi des mails n'est pas configuré (SMTP_HOST dans le fichier .env)")
		return
	}
	to, err := mail.NormalizeAddress(in.To)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	body := fmt.Sprintf("Ce mail confirme que l'envoi fonctionne.\n\nServeur : %s, port %d\nExpéditeur : %s\nEnvoyé le %s\n",
		s.mail.Host, s.mail.Port, s.mail.From, time.Now().In(s.mail.Location).Format("02/01/2006 à 15:04:05"))
	if err := s.send(r.Context(), mail.Message{To: to, Subject: "Mail de test du monitoring", Body: body}, true); err != nil {
		status := http.StatusBadGateway
		if strings.HasPrefix(err.Error(), "un mail de test") || strings.HasPrefix(err.Error(), "trop de mails") {
			status = http.StatusBadRequest
		}
		writeErr(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "sent", "to": to})
}

func (s *Server) listSubscribers(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListSubscribers(r.Context())
	if err != nil {
		dbErr(w, err)
		return
	}
	if list == nil {
		list = []model.Subscriber{}
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) deleteSubscriber(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.DeleteSubscriber(r.Context(), id); err != nil {
		dbErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
