// Package probe exécute une requête HTTP/HTTPS et mesure chaque phase.
package probe

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptrace"
	"strings"
	"sync"
	"time"

	"monitoring/internal/model"
)

// DNSServer impose le serveur DNS interrogé (« 1.1.1.1:53 »). Vide : résolveur du système.
var DNSServer string

// UserAgent est celui d'un navigateur (Chrome sous Windows) ; la recherche des icônes l'utilise aussi.
const UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36"

// browserHeaders : en-têtes envoyés par défaut, ceux d'un navigateur (Chrome sous Windows). Beaucoup de sites refusent
// (403) ou limitent (429) les requêtes qui ne ressemblent pas à celles d'un navigateur. Les en-têtes propres à une URL
// (champ headers) les remplacent. Accept-Encoding n'y figure pas : Go négocie gzip et décompresse tout seul.
var browserHeaders = map[string]string{
	"User-Agent":                UserAgent,
	"Accept":                    "text/html,application/xhtml+xml,application/xml;q=0.9,image/jxl,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7",
	"Accept-Language":           "fr-FR,fr;q=0.9,en-US;q=0.8,en;q=0.7",
	"Sec-Ch-Ua":                 `"Chromium";v="158", "Not.A/Brand";v="24", "Google Chrome";v="158"`,
	"Sec-Ch-Ua-Full-Version":    `"158.0.8127.37"`,
	"Sec-Ch-Ua-Mobile":          "?0",
	"Sec-Ch-Ua-Platform":        `"Windows"`,
	"Sec-Fetch-Dest":            "document",
	"Sec-Fetch-Mode":            "navigate",
	"Sec-Fetch-Site":            "none",
	"Sec-Fetch-User":            "?1",
	"Upgrade-Insecure-Requests": "1",
}

// BrowserHeaders retourne une copie des en-têtes d'un navigateur envoyés par défaut ; la recherche des icônes s'en sert
// aussi : un site qui refuse (403) les requêtes sans eux refuserait aussi son icône.
func BrowserHeaders() map[string]string { return maps.Clone(browserHeaders) }

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// Run exécute le check d'un monitor et retourne toujours un Check (jamais nil).
// Les erreurs réseau sont consignées dans Check.Error.
func Run(ctx context.Context, m model.Monitor) model.Check {
	chk := model.Check{MonitorID: m.ID, CheckedAt: time.Now().UTC()}

	ctx, cancel := context.WithTimeout(ctx, m.Timeout())
	defer cancel()

	var (
		mu                  sync.Mutex
		start               = time.Now()
		dnsStart, dnsDone   time.Time
		connStart, connDone time.Time
		tlsStart, tlsDone   time.Time
		wroteReq, firstByte time.Time
		tlsExpiry           *time.Time
		ip, dnsServer       string
	)
	// Redirections : chaque phase additionne tous les sauts, pour que la somme des phases fasse le temps total.
	// Le download d'un saut intermédiaire va de son premier octet au début du saut suivant (lecture de la réponse
	// de redirection).
	var dnsTotal, connTotal, tlsTotal, ttfbTotal, dlTotal time.Duration

	trace := &httptrace.ClientTrace{
		GetConn: func(string) { // début de chaque saut
			mu.Lock()
			if !firstByte.IsZero() {
				dlTotal += time.Since(firstByte)
			}
			wroteReq, firstByte = time.Time{}, time.Time{}
			mu.Unlock()
		},
		DNSStart: func(httptrace.DNSStartInfo) { mu.Lock(); dnsStart = time.Now(); mu.Unlock() },
		DNSDone: func(httptrace.DNSDoneInfo) {
			mu.Lock()
			dnsDone = time.Now()
			dnsTotal += dnsDone.Sub(dnsStart)
			mu.Unlock()
		},
		ConnectStart: func(_, _ string) {
			mu.Lock()
			if connStart.IsZero() || !connDone.IsZero() {
				connStart = time.Now()
				connDone = time.Time{}
			}
			mu.Unlock()
		},
		ConnectDone: func(_, _ string, err error) {
			mu.Lock()
			connDone = time.Now()
			connTotal += connDone.Sub(connStart)
			mu.Unlock()
		},
		TLSHandshakeStart: func() { mu.Lock(); tlsStart = time.Now(); mu.Unlock() },
		TLSHandshakeDone: func(cs tls.ConnectionState, err error) {
			mu.Lock()
			tlsDone = time.Now()
			tlsTotal += tlsDone.Sub(tlsStart)
			if err == nil && len(cs.PeerCertificates) > 0 {
				t := cs.PeerCertificates[0].NotAfter.UTC()
				tlsExpiry = &t
			}
			mu.Unlock()
		},
		GotConn: func(i httptrace.GotConnInfo) {
			if host, _, err := net.SplitHostPort(i.Conn.RemoteAddr().String()); err == nil {
				mu.Lock()
				ip = host // dernier saut en cas de redirection
				mu.Unlock()
			}
		},
		WroteRequest: func(httptrace.WroteRequestInfo) { mu.Lock(); wroteReq = time.Now(); mu.Unlock() },
		GotFirstResponseByte: func() {
			mu.Lock()
			firstByte = time.Now()
			if !wroteReq.IsZero() && firstByte.After(wroteReq) {
				ttfbTotal += firstByte.Sub(wroteReq)
			}
			mu.Unlock()
		},
	}

	fill := func() {
		mu.Lock()
		defer mu.Unlock()
		chk.DNSMs = ms(dnsTotal)
		chk.ConnectMs = ms(connTotal)
		chk.TLSMs = ms(tlsTotal)
		chk.TTFBMs = ms(ttfbTotal)
		chk.DownloadMs = ms(dlTotal)
		chk.TLSExpiry = tlsExpiry
		chk.IP = ip
		chk.DNSServer = dnsServer
	}

	method := strings.ToUpper(m.Method)
	if method == "" {
		method = http.MethodGet
	}
	var body io.Reader
	if m.Body != "" {
		body = strings.NewReader(m.Body)
	}
	req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), method, m.URL, body)
	if err != nil {
		chk.Error = err.Error()
		return chk
	}
	for k, v := range browserHeaders {
		req.Header.Set(k, v)
	}
	for k, v := range m.Headers {
		req.Header.Set(k, v)
	}

	// Résolveur Go : sa fonction Dial reçoit l'adresse du serveur DNS réellement interrogé.
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			if DNSServer != "" {
				address = DNSServer
			}
			if host, _, err := net.SplitHostPort(address); err == nil {
				mu.Lock()
				dnsServer = host
				mu.Unlock()
			}
			var d net.Dialer
			return d.DialContext(ctx, network, address)
		},
	}
	dialer := &net.Dialer{Timeout: 30 * time.Second, Resolver: resolver}

	client := &http.Client{
		// Pas de keep-alive : chaque check mesure une connexion complète (DNS+TCP+TLS).
		Transport: &http.Transport{
			Proxy:             http.ProxyFromEnvironment,
			DialContext:       dialer.DialContext,
			DisableKeepAlives: true,
			// Un transport personnalisé désactive HTTP/2 par défaut ; les navigateurs l'utilisent, et certains sites
			// (Instagram) répondent 429 en HTTP/1.1.
			ForceAttemptHTTP2:   true,
			TLSHandshakeTimeout: m.Timeout(),
		},
	}
	if !m.FollowRedirects {
		client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	} else {
		client.CheckRedirect = func(_ *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("trop de redirections")
			}
			return nil
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		chk.TotalMs = ms(time.Since(start))
		chk.Error = cleanErr(err)
		// Requête envoyée mais aucun octet reçu : l'attente est du TTFB. Sans cela, un serveur qui ne répond
		// pas ferait disparaître le temps passé à attendre, et on ne verrait pas où ça bloque.
		mu.Lock()
		if !wroteReq.IsZero() && firstByte.IsZero() {
			ttfbTotal += time.Since(wroteReq)
		}
		// Une phase commencée mais jamais terminée (connexion qui n'aboutit pas, handshake sans réponse…) :
		// le temps écoulé depuis son début est le temps passé à attendre dans cette phase.
		at := time.Now()
		if !firstByte.IsZero() { // réponse reçue puis abandonnée (trop de redirections, coupure…)
			dlTotal += at.Sub(firstByte)
		}
		if !dnsStart.IsZero() && !dnsDone.After(dnsStart) {
			dnsTotal += at.Sub(dnsStart)
		}
		if !connStart.IsZero() && connDone.IsZero() {
			connTotal += at.Sub(connStart)
		}
		if !tlsStart.IsZero() && !tlsDone.After(tlsStart) {
			tlsTotal += at.Sub(tlsStart)
		}
		mu.Unlock()
		fill()
		return chk
	}
	defer resp.Body.Close()

	// Téléchargement : on lit tout le body (plafonné) et on chronomètre
	// depuis le premier octet reçu.
	maxBody := m.MaxBodyBytes
	if maxBody <= 0 {
		maxBody = 10 << 20
	}
	var (
		n       int64
		copyErr error
		matched = true
	)
	if m.ExpectedBody != "" {
		// Le texte n'est cherché que dans les maxBody premiers octets.
		data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
		n, copyErr = int64(len(data)), err
		matched = bytes.Contains(data, []byte(m.ExpectedBody))
	} else {
		n, copyErr = io.Copy(io.Discard, io.LimitReader(resp.Body, maxBody))
	}
	end := time.Now()

	mu.Lock()
	chk.StatusCode = resp.StatusCode
	chk.SizeBytes = n
	chk.TotalMs = ms(end.Sub(start))
	if !firstByte.IsZero() {
		dlTotal += end.Sub(firstByte)
	}
	mu.Unlock()
	fill()

	switch {
	case copyErr != nil:
		chk.Error = "lecture du body: " + cleanErr(copyErr)
	case !statusOK(m.ExpectedStatus, resp.StatusCode):
		if m.ExpectedStatus != 0 {
			chk.Error = fmt.Sprintf("statut %d (attendu %d)", resp.StatusCode, m.ExpectedStatus)
		} else {
			chk.Error = fmt.Sprintf("statut %d", resp.StatusCode)
		}
	case !matched:
		chk.Error = fmt.Sprintf("texte attendu introuvable dans la réponse: %q", m.ExpectedBody)
	default:
		chk.Success = true
	}
	return chk
}

func statusOK(expected, got int) bool {
	if expected != 0 {
		return got == expected
	}
	return got >= 200 && got < 400
}

func cleanErr(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	// Go cite le serveur DNS du système dans ses erreurs (« lookup x on 127.0.0.11:53 »), même quand la question
	// est partie vers le serveur imposé par DNS_SERVER : on remet le bon.
	var dnsErr *net.DNSError
	if DNSServer != "" && errors.As(err, &dnsErr) && dnsErr.Server != "" {
		dnsErr.Server = DNSServer
	}
	return err.Error()
}
