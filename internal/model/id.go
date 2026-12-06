package model

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"database/sql/driver"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"sync/atomic"
)

// ID est l'identifiant d'une ressource (domaine, URL, mesure, incident, abonné, identifiant de connexion).
//
// En base et dans le code, c'est un entier ; partout où il sort (JSON, adresses, liens des mails), c'est un texte de
// 10 caractères (chiffres et lettres, comme sur YouTube) : l'entier passe dans une permutation à clé secrète, donc
// les identifiants n'ont aucun ordre, on ne peut ni deviner ceux des autres ni les énumérer. La clé est créée une
// fois (voir db.IDKey) : la changer change tous les identifiants affichés, jamais les données.
type ID int64

const (
	idLen    = 10
	idBits   = 58 // 2^58 < 62^10 : toujours 10 caractères
	idHalf   = idBits / 2
	idMask   = 1<<idHalf - 1
	idRounds = 6
	alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

// ErrNoIDKey : la clé des identifiants n'a pas été chargée (UseIDKey).
var ErrNoIDKey = errors.New("clé des identifiants non initialisée")

var idCipher atomic.Pointer[cipher.Block]

// UseIDKey installe la clé qui brouille les identifiants. À appeler une fois au démarrage (checker et API la
// partagent : les liens des mails doivent mener aux mêmes pages que l'interface).
func UseIDKey(secret []byte) error {
	if len(secret) < 16 {
		return errors.New("clé des identifiants trop courte")
	}
	sum := sha256.Sum256(secret)
	block, err := aes.NewCipher(sum[:16])
	if err != nil {
		return err
	}
	idCipher.Store(&block)
	return nil
}

// round est la fonction de tour du réseau de Feistel : un chiffrement AES du demi-bloc et du numéro de tour.
func round(b cipher.Block, n int, half uint64) uint64 {
	var in, out [16]byte
	binary.BigEndian.PutUint64(in[:8], half)
	in[8] = byte(n)
	b.Encrypt(out[:], in[:])
	return binary.BigEndian.Uint64(out[:8]) & idMask
}

// permute applique le réseau de Feistel (sens aller ou retour) : une bijection de [0, 2^58[ sur lui-même.
func permute(b cipher.Block, v uint64, decrypt bool) uint64 {
	l, r := v>>idHalf, v&idMask
	if !decrypt {
		for i := 0; i < idRounds; i++ {
			l, r = r, l^round(b, i, r)
		}
	} else {
		for i := idRounds - 1; i >= 0; i-- {
			l, r = r^round(b, i, l), l
		}
	}
	return l<<idHalf | r
}

// Encode donne le texte de l'identifiant (10 caractères).
func (id ID) Encode() (string, error) {
	b := idCipher.Load()
	if b == nil {
		return "", ErrNoIDKey
	}
	if id < 0 || uint64(id) >= 1<<idBits {
		return "", fmt.Errorf("identifiant hors limites: %d", int64(id))
	}
	v := permute(*b, uint64(id), false)
	var out [idLen]byte
	for i := idLen - 1; i >= 0; i-- {
		out[i] = alphabet[v%62]
		v /= 62
	}
	return string(out[:]), nil
}

// ParseID lit un identifiant tel que l'API le montre. ok est faux pour tout texte qui n'en est pas un.
func ParseID(s string) (ID, bool) {
	b := idCipher.Load()
	if b == nil || len(s) != idLen {
		return 0, false
	}
	var v uint64
	for i := 0; i < idLen; i++ {
		d := indexOf(s[i])
		if d < 0 {
			return 0, false
		}
		v = v*62 + uint64(d)
	}
	if v >= 1<<idBits {
		return 0, false
	}
	id := permute(*b, v, true)
	if id == 0 {
		return 0, false
	}
	return ID(id), true
}

func indexOf(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'A' && c <= 'Z':
		return int(c-'A') + 10
	case c >= 'a' && c <= 'z':
		return int(c-'a') + 36
	}
	return -1
}

// String : le texte de l'identifiant (le nombre brut tant que la clé n'est pas chargée, par exemple dans les tests).
func (id ID) String() string {
	if s, err := id.Encode(); err == nil {
		return s
	}
	return strconv.FormatInt(int64(id), 10)
}

func (id ID) MarshalJSON() ([]byte, error) {
	s, err := id.Encode()
	if err != nil {
		return nil, err
	}
	return json.Marshal(s)
}

func (id *ID) UnmarshalJSON(b []byte) error {
	if string(b) == "null" { // par convention : sans effet
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return errors.New("identifiant invalide")
	}
	v, ok := ParseID(s)
	if !ok {
		return errors.New("identifiant invalide")
	}
	*id = v
	return nil
}

// Value et Scan : la base ne connaît que l'entier.
func (id ID) Value() (driver.Value, error) { return int64(id), nil }

func (id *ID) Scan(src any) error {
	switch v := src.(type) {
	case int64:
		*id = ID(v)
	case nil:
		*id = 0
	default:
		return fmt.Errorf("identifiant: type %T inattendu", src)
	}
	return nil
}
