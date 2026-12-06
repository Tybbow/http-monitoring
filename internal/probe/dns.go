package probe

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// DNSServerFor traduit le réglage DNS_SERVER en adresse « hôte:port » à interroger ("" = résolveur du système).
// Valeurs acceptées : systeme (ou vide), cloudflare, google, ou l'adresse IP d'un serveur DNS, avec ou sans port
// (10.0.0.53, 10.0.0.53:5353, 2001:db8::53, [2001:db8::53]:5353). « systeme » est le choix à faire en entreprise :
// seul le DNS de la machine connaît les noms internes (intranet.entreprise.local…).
func DNSServerFor(value string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(value))
	switch v {
	case "", "systeme", "système", "system":
		return "", nil
	case "cloudflare":
		return "1.1.1.1:53", nil
	case "google":
		return "8.8.8.8:53", nil
	}
	if ip := net.ParseIP(v); ip != nil {
		return net.JoinHostPort(ip.String(), "53"), nil
	}
	if host, port, err := net.SplitHostPort(v); err == nil {
		if ip := net.ParseIP(host); ip != nil {
			if p, err := strconv.Atoi(port); err == nil && p > 0 && p < 65536 {
				return net.JoinHostPort(ip.String(), port), nil
			}
		}
	}
	return "", fmt.Errorf("DNS_SERVER doit valoir systeme, cloudflare, google ou l'adresse IP d'un serveur DNS (reçu %q)", value)
}

// Dialer ouvre les connexions comme les checks : les noms sont résolus par le serveur DNS imposé (DNSServer), pas par
// celui de la machine. Sinon un site interne que le checker atteint ne le serait pas par la recherche d'icônes.
func Dialer() *net.Dialer {
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			if a := DNSAddr(); a != "" {
				address = a
			}
			var d net.Dialer
			return d.DialContext(ctx, network, address)
		},
	}
	return &net.Dialer{Timeout: 30 * time.Second, Resolver: resolver}
}

// EffectiveDNS : le réglage de la page Paramètres l'emporte sur DNS_SERVER (variable d'environnement) quand il existe.
func EffectiveDNS(stored, env string) string {
	if strings.TrimSpace(stored) != "" {
		return stored
	}
	return env
}
