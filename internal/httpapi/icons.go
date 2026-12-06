package httpapi

import (
	"bytes"
	"context"
	"encoding/base64"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"monitoring/internal/favicon"
	"monitoring/internal/model"
)

// Icône d'un domaine (vue « Favicons »). Elle est cherchée sur le site à l'ajout d'une URL, en tâche de fond ; le
// formulaire d'une URL permet aussi de la saisir à la main (champ icon_url, adresse d'une image).

// GET /api/domains/{id}/icon : l'image. L'interface ajoute ?v=<icon_v> à l'adresse : l'image est mise en cache par le
// navigateur et le numéro change avec elle.
func (s *Server) domainIcon(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	data, ctype, updated, err := s.store.IconImage(r.Context(), id)
	if err != nil {
		dbErr(w, err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Set("Cache-Control", "public, max-age=86400")
	h.Set("X-Content-Type-Options", "nosniff")
	// Un SVG ouvert directement dans le navigateur ne doit exécuter aucun script.
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	http.ServeContent(w, r, "", updated, bytes.NewReader(data))
}

// POST /api/favicon {"url": "https://exemple.fr/"} : cherche le favicon du site, sans rien enregistrer (champ « Icône »
// des formulaires). Réponse : icon_url (adresse trouvée) et preview (image en data:) ; deux champs vides si rien n'est trouvé.
func (s *Server) findFavicon(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL string `json:"url"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	out := map[string]string{"icon_url": "", "preview": ""}
	if ic, err := favicon.Find(ctx, in.URL); err == nil {
		out["icon_url"] = ic.URL
		out["preview"] = "data:" + ic.ContentType + ";base64," + base64.StdEncoding.EncodeToString(ic.Data)
	}
	writeJSON(w, http.StatusOK, out)
}

// manualIcon télécharge l'icône saisie dans un formulaire. Champ vide : nil, true (recherche automatique).
// Adresse inutilisable : la réponse d'erreur est envoyée et false retourné.
func manualIcon(ctx context.Context, w http.ResponseWriter, raw string) (*model.Icon, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, true
	}
	ic, err := favicon.Fetch(ctx, raw)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "icône : cette adresse ne renvoie pas une image utilisable (PNG, ICO, SVG, GIF, JPEG ou WebP, 512 Ko au plus)")
		return nil, false
	}
	return ic, true
}

// setIcon applique l'icône d'un formulaire : saisie (enregistrée telle quelle), ou nil (recherche automatique).
func (s *Server) setIcon(ctx context.Context, domainID model.ID, pageURL string, icon *model.Icon) error {
	if icon == nil {
		s.searchIcon(domainID, pageURL)
		return nil
	}
	return s.store.SaveIcon(ctx, domainID, *icon, true)
}

// searchIcon cherche l'icône d'un domaine sur son site, sans faire attendre la requête en cours. Rien n'est fait si le
// domaine en a déjà une, ou si elle a été saisie à la main.
func (s *Server) searchIcon(domainID model.ID, pageURL string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		if need, err := s.store.NeedsIcon(ctx, domainID); err != nil || !need {
			return
		}
		ic, err := favicon.Refresh(ctx, s.store, domainID, pageURL)
		switch {
		case err != nil:
			slog.Error("icône du domaine", "domain", domainID, "err", err)
		case ic != nil:
			slog.Info("icône trouvée", "domain", domainID, "url", ic.URL, "octets", len(ic.Data))
		default:
			slog.Info("aucune icône trouvée", "domain", domainID, "page", pageURL)
		}
	}()
}
