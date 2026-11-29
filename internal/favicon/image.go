package favicon

import (
	"bytes"
	"regexp"
)

// picture : ce que l'on sait d'une image reconnue.
type picture struct {
	ctype  string // type MIME à servir, d'après le contenu et non d'après l'en-tête du serveur
	px     int    // plus grand côté (plus grande entrée d'un ICO) ; 0 si inconnu ou vectoriel
	svg    bool
	themed bool // SVG dont les couleurs changent avec le thème clair ou sombre du système
}

// inspect reconnaît une image à ses premiers octets : un site qui répond « 200 » avec une page HTML à la place de
// /favicon.ico ne doit pas passer pour une icône.
func inspect(b []byte) (picture, bool) {
	switch {
	case len(b) >= 24 && string(b[:8]) == "\x89PNG\r\n\x1a\n" && string(b[12:16]) == "IHDR":
		return sized("image/png", int(be32(b[16:])), int(be32(b[20:])))
	case len(b) >= 6 && b[0] == 0 && b[1] == 0 && b[2] == 1 && b[3] == 0:
		return parseICO(b)
	case len(b) >= 10 && (string(b[:6]) == "GIF87a" || string(b[:6]) == "GIF89a"):
		return sized("image/gif", int(le16(b[6:])), int(le16(b[8:])))
	case len(b) >= 4 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF:
		return parseJPEG(b)
	case len(b) >= 30 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP":
		return parseWebP(b)
	case svgStart.Match(b[:min(len(b), 4096)]):
		return picture{ctype: "image/svg+xml", svg: true, themed: bytes.Contains(bytes.ToLower(b), []byte("prefers-color-scheme"))}, true
	}
	return picture{}, false
}

// Début d'un SVG : déclaration XML, commentaires et doctype éventuels, puis <svg. Une page HTML qui contient un
// <svg> plus loin n'est pas reconnue.
var svgStart = regexp.MustCompile(`(?is)^\x{FEFF}?\s*(?:<\?xml[^>]*\?>\s*)?(?:<!--.*?-->\s*)*(?:<!DOCTYPE[^>]*>\s*)?(?:<!--.*?-->\s*)*<svg[\s>]`)

func be32(b []byte) uint32 {
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
}
func be16(b []byte) int    { return int(b[0])<<8 | int(b[1]) }
func le16(b []byte) uint16 { return uint16(b[0]) | uint16(b[1])<<8 }
func le32(b []byte) int    { return int(b[0]) | int(b[1])<<8 | int(b[2])<<16 | int(b[3])<<24 }

// sized valide des dimensions : nulles ou démesurées, ce n'est pas une icône.
func sized(ctype string, w, h int) (picture, bool) {
	if w <= 0 || h <= 0 || w > 16384 || h > 16384 {
		return picture{}, false
	}
	return picture{ctype: ctype, px: max(w, h)}, true
}

// parseICO : l'en-tête annonce le nombre d'images (16, 32, 48 px…) ; on retient la plus grande.
func parseICO(b []byte) (picture, bool) {
	n := int(le16(b[4:]))
	if n == 0 || n > 256 || len(b) < 6+16*n {
		return picture{}, false
	}
	px := 0
	for i := 0; i < n; i++ {
		e := b[6+16*i:]
		w, h := int(e[0]), int(e[1])
		if w == 0 { // 0 signifie 256
			w = 256
		}
		if h == 0 {
			h = 256
		}
		if off := le32(e[12:]); off < 6+16*n || off >= len(b) {
			return picture{}, false
		}
		px = max(px, w, h)
	}
	return picture{ctype: "image/x-icon", px: px}, true
}

// parseJPEG : les dimensions sont dans le premier segment « start of frame ».
func parseJPEG(b []byte) (picture, bool) {
	for i := 2; i+9 < len(b); {
		if b[i] != 0xFF {
			i++
			continue
		}
		m := b[i+1]
		switch {
		case m == 0xFF:
			i++
		case m == 0x01 || (m >= 0xD0 && m <= 0xD8):
			i += 2
		case m >= 0xC0 && m <= 0xCF && m != 0xC4 && m != 0xC8 && m != 0xCC:
			return sized("image/jpeg", be16(b[i+7:]), be16(b[i+5:]))
		default:
			i += 2 + be16(b[i+2:])
		}
	}
	return picture{ctype: "image/jpeg"}, true // image valide dont la taille n'a pas été trouvée
}

// parseWebP : trois variantes (VP8X étendu, VP8 avec perte, VP8L sans perte).
func parseWebP(b []byte) (picture, bool) {
	switch string(b[12:16]) {
	case "VP8X":
		w := 1 + (int(b[24]) | int(b[25])<<8 | int(b[26])<<16)
		h := 1 + (int(b[27]) | int(b[28])<<8 | int(b[29])<<16)
		return sized("image/webp", w, h)
	case "VP8 ":
		return sized("image/webp", int(le16(b[26:])&0x3FFF), int(le16(b[28:])&0x3FFF))
	case "VP8L":
		v := uint32(b[21]) | uint32(b[22])<<8 | uint32(b[23])<<16 | uint32(b[24])<<24
		return sized("image/webp", int(v&0x3FFF)+1, int((v>>14)&0x3FFF)+1)
	}
	return picture{}, false
}
