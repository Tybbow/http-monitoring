package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"monitoring/internal/model"
)

// secretPayload : ce qui est chiffré dans la colonne secret.
type secretPayload struct {
	Secret string `json:"s"`
}

// invalidErr : donnée refusée, dont le message est destiné à l'utilisateur tel quel.
type invalidErr string

func (e invalidErr) Error() string        { return string(e) }
func (e invalidErr) Is(target error) bool { return target == ErrInvalid }

func invalid(msg string) error { return invalidErr(msg) }

var credentialKinds = map[string]bool{"basic": true, "bearer": true, "header": true}

// CredentialInput : création ou modification. Secret vide à la modification = valeur conservée.
type CredentialInput struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	HeaderName string `json:"header_name"`
	Username   string `json:"username"`
	Secret     string `json:"secret"`
}

func (in *CredentialInput) clean(creating bool) error {
	in.Name, in.Kind = strings.TrimSpace(in.Name), strings.TrimSpace(in.Kind)
	in.HeaderName, in.Username = strings.TrimSpace(in.HeaderName), strings.TrimSpace(in.Username)
	switch {
	case in.Name == "":
		return invalid("le nom de l'identifiant est obligatoire")
	case len(in.Name) > 80:
		return invalid("nom trop long (80 caractères au plus)")
	case !credentialKinds[in.Kind]:
		return invalid("type inconnu (basic, bearer ou header)")
	case in.Kind == "basic" && in.Username == "":
		return invalid("l'identifiant Basic demande un nom d'utilisateur")
	case in.Kind == "header" && !ValidHeaderName(in.HeaderName):
		return invalid("nom d'en-tête invalide")
	case creating && in.Secret == "":
		return invalid("la valeur secrète est obligatoire")
	}
	if in.Kind != "header" {
		in.HeaderName = ""
	}
	if in.Kind != "basic" {
		in.Username = ""
	}
	return nil
}

// ValidHeaderName : un en-tête HTTP est un « token » (lettres, chiffres, tiret).
func ValidHeaderName(s string) bool {
	if s == "" || len(s) > 100 {
		return false
	}
	for _, c := range s {
		if !(c == '-' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
			return false
		}
	}
	return true
}

func (s *Store) seal(secret string) ([]byte, error) {
	raw, _ := json.Marshal(secretPayload{secret})
	return s.Secrets.Seal(raw)
}

const credentialCols = `c.id, c.name, c.kind, c.header_name, c.username, c.created_at, c.updated_at,
	(SELECT count(*) FROM monitors m WHERE m.credential_id = c.id)`

func scanCredential(sc interface{ Scan(...any) error }) (model.Credential, error) {
	var c model.Credential
	err := sc.Scan(&c.ID, &c.Name, &c.Kind, &c.HeaderName, &c.Username, &c.CreatedAt, &c.UpdatedAt, &c.UsedBy)
	return c, err
}

func (s *Store) ListCredentials(ctx context.Context) ([]model.Credential, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+credentialCols+` FROM credentials c ORDER BY lower(c.name)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Credential{}
	for rows.Next() {
		c, err := scanCredential(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) GetCredential(ctx context.Context, id model.ID) (model.Credential, error) {
	return scanCredential(s.DB.QueryRowContext(ctx, `SELECT `+credentialCols+` FROM credentials c WHERE c.id = $1`, id))
}

func nameTaken(err error) error {
	if err != nil && strings.Contains(err.Error(), "credentials_name_key") {
		return invalid("un identifiant porte déjà ce nom")
	}
	return err
}

func (s *Store) CreateCredential(ctx context.Context, in CredentialInput) (model.Credential, error) {
	if err := in.clean(true); err != nil {
		return model.Credential{}, err
	}
	sealed, err := s.seal(in.Secret)
	if err != nil {
		return model.Credential{}, invalid(err.Error())
	}
	var id model.ID
	err = s.DB.QueryRowContext(ctx, `INSERT INTO credentials(name, kind, header_name, username, secret)
		VALUES($1,$2,$3,$4,$5) RETURNING id`, in.Name, in.Kind, in.HeaderName, in.Username, sealed).Scan(&id)
	if err != nil {
		return model.Credential{}, nameTaken(err)
	}
	return s.GetCredential(ctx, id)
}

// UpdateCredential modifie un identifiant. Les URL qui l'utilisent sont marquées modifiées : le checker les relance
// et lit la nouvelle valeur.
func (s *Store) UpdateCredential(ctx context.Context, id model.ID, in CredentialInput) (model.Credential, error) {
	if err := in.clean(false); err != nil {
		return model.Credential{}, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return model.Credential{}, err
	}
	defer tx.Rollback()
	var res sql.Result
	if in.Secret == "" {
		res, err = tx.ExecContext(ctx, `UPDATE credentials SET name=$2, kind=$3, header_name=$4, username=$5, updated_at=now() WHERE id=$1`,
			id, in.Name, in.Kind, in.HeaderName, in.Username)
	} else {
		var sealed []byte
		if sealed, err = s.seal(in.Secret); err != nil {
			return model.Credential{}, invalid(err.Error())
		}
		res, err = tx.ExecContext(ctx, `UPDATE credentials SET name=$2, kind=$3, header_name=$4, username=$5, secret=$6, updated_at=now() WHERE id=$1`,
			id, in.Name, in.Kind, in.HeaderName, in.Username, sealed)
	}
	if err != nil {
		return model.Credential{}, nameTaken(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.Credential{}, sql.ErrNoRows
	}
	if _, err := tx.ExecContext(ctx, `UPDATE monitors SET updated_at = now() WHERE credential_id = $1`, id); err != nil {
		return model.Credential{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.Credential{}, err
	}
	return s.GetCredential(ctx, id)
}

// DeleteCredential refuse de supprimer un identifiant encore utilisé et nomme les URL concernées.
func (s *Store) DeleteCredential(ctx context.Context, id model.ID) error {
	rows, err := s.DB.QueryContext(ctx, `SELECT name FROM monitors WHERE credential_id = $1 ORDER BY id LIMIT 6`, id)
	if err != nil {
		return err
	}
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			rows.Close()
			return err
		}
		names = append(names, n)
	}
	rows.Close()
	if len(names) > 0 {
		more := ""
		if len(names) > 5 {
			names, more = names[:5], " et d'autres"
		}
		return invalid(fmt.Sprintf("identifiant utilisé par %s%s : retirez-le de ces URL d'abord", strings.Join(names, ", "), more))
	}
	res, err := s.DB.ExecContext(ctx, `DELETE FROM credentials WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// CredentialExists : l'identifiant choisi pour une URL existe-t-il ?
func (s *Store) CredentialExists(ctx context.Context, id model.ID) (bool, error) {
	var one int
	err := s.DB.QueryRowContext(ctx, `SELECT 1 FROM credentials WHERE id = $1`, id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// ResolveAuth charge et déchiffre l'identifiant de l'URL, juste avant la requête. Une erreur de lecture est inscrite
// dans m.AuthErr : la requête ne part pas (elle partirait sans authentification et le 401 ferait croire à une panne).
func (s *Store) ResolveAuth(ctx context.Context, m *model.Monitor) {
	m.Auth, m.AuthErr = nil, ""
	if m.CredentialID == nil {
		return
	}
	var (
		a      model.Auth
		sealed []byte
	)
	err := s.DB.QueryRowContext(ctx, `SELECT name, kind, header_name, username, secret FROM credentials WHERE id = $1`, *m.CredentialID).
		Scan(&a.Name, &a.Kind, &a.HeaderName, &a.Username, &sealed)
	if err != nil {
		m.AuthErr = "identifiant introuvable"
		return
	}
	raw, err := s.Secrets.Open(sealed)
	if err != nil {
		m.AuthErr = fmt.Sprintf("identifiant « %s » illisible : %v", a.Name, err)
		return
	}
	var p secretPayload
	if json.Unmarshal(raw, &p) != nil {
		m.AuthErr = fmt.Sprintf("identifiant « %s » illisible", a.Name)
		return
	}
	a.Secret = p.Secret
	m.Auth = &a
}
