package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"sync"
	"time"

	"monitoring/internal/db"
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
func (s *Server) mailReady(w http.ResponseWriter, r *http.Request) (mail.Config, bool) {
	cfg := s.mailCfg(r.Context())
	if !cfg.Configured() || cfg.PublicURL == "" {
		writeErr(w, http.StatusBadRequest, "les alertes par mail ne sont pas configurées sur ce serveur (réglages d'envoi et adresse de l'interface, dans l'administration)")
		return cfg, false
	}
	return cfg, true
}

func (s *Server) send(ctx context.Context, cfg mail.Config, m mail.Message, test bool) error {
	if err := s.budget.take(test); err != nil {
		return err
	}
	if err := cfg.Send(ctx, m); err != nil {
		slog.Error("envoi d'un mail", "à", m.To, "err", err)
		if test { // l'administrateur règle l'envoi : il lui faut la vraie raison (identifiants refusés, port fermé…)
			return err
		}
		return errors.New("le mail n'a pas pu partir, réessayez plus tard")
	}
	return nil
}

// subscribe : POST /api/subscriptions {email, domain_id}, {email, group_id} ou {email, all: true}.
func (s *Server) subscribe(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string   `json:"email"`
		DomainID model.ID `json:"domain_id"`
		GroupID  model.ID `json:"group_id"`
		All      bool     `json:"all"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	cfg, ok := s.mailReady(w, r)
	if !ok {
		return
	}
	email, err := mail.NormalizeAddress(in.Email)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if !in.All && in.DomainID <= 0 && in.GroupID <= 0 {
		writeErr(w, http.StatusBadRequest, "domain_id, group_id ou all requis")
		return
	}
	var res db.Subscription
	if in.GroupID > 0 && !in.All {
		res, err = s.store.SubscribeGroup(r.Context(), email, in.GroupID, mail.Token())
	} else {
		res, err = s.store.Subscribe(r.Context(), email, in.DomainID, in.All, mail.Token())
	}
	if err != nil {
		dbErr(w, err)
		return
	}
	// what : de quoi l'on parle (« example.com », « le groupe « Production » »), of : le même, précédé de « de ».
	sub, what, of := res.Subscriber, res.Domain, "de "+res.Domain
	switch {
	case in.All:
		what, of = "tous les domaines", "de tous les domaines"
	case in.GroupID > 0:
		what, of = "le groupe « "+res.Domain+" »", "du groupe « "+res.Domain+" »"
	}
	link := cfg.Link("/abonnement?jeton=" + sub.Token)

	switch {
	case !sub.Confirmed:
		// Adresse pas encore confirmée : un mail de confirmation, pas plus d'un toutes les 10 minutes.
		if !res.Created && time.Since(res.InvitedAt) < reinviteAfter {
			writeJSON(w, http.StatusOK, map[string]string{"status": "pending_recent", "email": email})
			return
		}
		body := fmt.Sprintf("Bonjour,\n\nQuelqu'un a demandé que cette adresse reçoive un mail à chaque panne %s.\n\n"+
			"Pour la confirmer, ouvrez ce lien puis cliquez sur « Confirmer » :\n%s\n\n"+
			"Sans confirmation, vous ne recevrez rien. Si vous n'êtes pas à l'origine de cette demande, ignorez ce mail.\n", of, link)
		if err := s.send(r.Context(), cfg, mail.Message{To: email, Subject: "Confirmez vos alertes pour " + what, Body: body}, false); err != nil {
			writeErr(w, http.StatusBadGateway, err.Error())
			return
		}
		_ = s.store.MarkInvited(r.Context(), sub.ID)
		writeJSON(w, http.StatusOK, map[string]string{"status": "pending", "email": email})
	case !res.Added:
		writeJSON(w, http.StatusOK, map[string]string{"status": "already", "email": email})
	default:
		// Adresse déjà confirmée : l'abonnement est actif tout de suite ; un mail le signale (avec de quoi l'annuler).
		body := fmt.Sprintf("Bonjour,\n\nVous recevrez désormais un mail quand %s, puis quand c'est rétabli.\n\n"+
			"Gérer ou arrêter ces alertes :\n%s\n", when(in.GroupID > 0 && !in.All, what), link)
		_ = s.send(r.Context(), cfg, mail.Message{To: email, Subject: "Alertes activées pour " + what, Body: body, Unsubscribe: link}, false)
		writeJSON(w, http.StatusOK, map[string]string{"status": "subscribed", "email": email})
	}
}

// when : la phrase qui annonce ce qui déclenche un mail.
func when(group bool, what string) string {
	if group {
		return what + " est en panne ou lent"
	}
	return "une URL de " + what + " tombe en panne"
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

// unsubscribe : POST /api/subscription/unsubscribe {token, domain_id ou group_id} ; sans eux, tout est arrêté.
func (s *Server) unsubscribe(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token    string   `json:"token"`
		DomainID model.ID `json:"domain_id"`
		GroupID  model.ID `json:"group_id"`
	}
	if !decodeBody(w, r, &in) || !tokenOK(w, in.Token) {
		return
	}
	var err error
	if in.GroupID > 0 {
		err = s.store.UnsubscribeGroup(r.Context(), in.Token, in.GroupID)
	} else {
		err = s.store.Unsubscribe(r.Context(), in.Token, in.DomainID)
	}
	if err != nil {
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
