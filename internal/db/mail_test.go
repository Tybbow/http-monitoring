package db

import (
	"context"
	"errors"
	"strings"
	"testing"

	"monitoring/internal/mail"
	"monitoring/internal/secrets"
)

func TestMailSettings(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()
	// Réglage existant gardé puis remis tel quel : la base de test peut servir à autre chose.
	old, had, err := s.Setting(ctx, settingMail)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if had {
			s.SetSetting(ctx, settingMail, old)
		} else {
			s.ResetMail(ctx)
		}
	})
	s.ResetMail(ctx)

	env := mail.Config{Host: "smtp.env.example", Port: 587, From: "env@exemple.com", Password: "pw-env", Location: nil}
	cfg, fromDB, err := s.MailConfig(ctx, env)
	if err != nil || fromDB || cfg.Host != "smtp.env.example" {
		t.Fatalf("sans réglage enregistré, le .env s'applique : %+v %v %v", cfg, fromDB, err)
	}

	in := MailInput{Host: "smtp.base.example", Port: 465, User: "notif@exemple.com", Password: "TOPSECRETMOTDEPASSE",
		From: "ntwrkperf <notif@exemple.com>", PublicURL: "https://suivi.exemple.com/", Timezone: "Europe/Paris"}
	// Sans SECRETS_KEY, un mot de passe ne s'enregistre pas, et le message le dit.
	if err := s.SaveMail(ctx, in); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "SECRETS_KEY") {
		t.Fatalf("sans clé : %v", err)
	}
	box, err := secrets.New("cle-de-test-pour-le-mail")
	if err != nil {
		t.Fatal(err)
	}
	s.Secrets = box
	if err := s.SaveMail(ctx, in); err != nil {
		t.Fatal(err)
	}
	raw, _, _ := s.Setting(ctx, settingMail)
	if strings.Contains(raw, "TOPSECRETMOTDEPASSE") {
		t.Fatalf("le mot de passe est écrit en clair : %s", raw)
	}
	cfg, fromDB, err = s.MailConfig(ctx, env)
	if err != nil || !fromDB {
		t.Fatalf("lecture : %v %v", fromDB, err)
	}
	if cfg.Host != "smtp.base.example" || cfg.Password != "TOPSECRETMOTDEPASSE" || cfg.From != "notif@exemple.com" ||
		cfg.PublicURL != "https://suivi.exemple.com" || cfg.Location.String() != "Europe/Paris" {
		t.Fatalf("réglages relus : %+v", cfg)
	}

	// Une autre clé ne lit pas le mot de passe, et le .env ne le remplace pas en silence.
	other, _ := secrets.New("une-autre-cle-de-test-16")
	s.Secrets = other
	if _, _, err := s.MailConfig(ctx, env); err == nil {
		t.Fatal("réglages lus avec une autre clé")
	}
	s.Secrets = box

	// Validation.
	for name, bad := range map[string]MailInput{
		"serveur avec port": {Host: "smtp.exemple.com:587", From: "a@exemple.com"},
		"fuseau inconnu":    {Host: "smtp.exemple.com", From: "a@exemple.com", Timezone: "Nulle/Part"},
		"sans expéditeur":   {Host: "smtp.exemple.com"},
		"port invalide":     {Host: "smtp.exemple.com", From: "a@exemple.com", Port: 70000},
	} {
		if err := s.SaveMail(ctx, bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s : %v", name, err)
		}
	}

	// Sans identifiant, pas de mot de passe gardé ; sans serveur, envoi désactivé.
	if err := s.SaveMail(ctx, MailInput{Host: "relais.local", From: "a@exemple.com", Password: "ignoré"}); err != nil {
		t.Fatal(err)
	}
	if cfg, _, _ := s.MailConfig(ctx, env); cfg.Password != "" || cfg.User != "" {
		t.Errorf("mot de passe sans identifiant : %+v", cfg)
	}
	if err := s.SaveMail(ctx, MailInput{}); err != nil {
		t.Fatal(err)
	}
	if cfg, fromDB, _ := s.MailConfig(ctx, env); !fromDB || cfg.Configured() {
		t.Errorf("serveur vide : l'envoi doit être désactivé, sans retomber sur le .env : %+v", cfg)
	}

	if err := s.ResetMail(ctx); err != nil {
		t.Fatal(err)
	}
	if cfg, fromDB, _ := s.MailConfig(ctx, env); fromDB || cfg.Host != "smtp.env.example" {
		t.Errorf("retour au .env : %+v", cfg)
	}
}
