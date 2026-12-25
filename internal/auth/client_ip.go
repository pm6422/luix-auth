package auth

import (
	"net"
	"net/http"
	"strings"
)

// ClientIP extracts the client's real IP address for rate limiting, lockouts, and audit logs.
// Security warning: set trustProxy to true only when the port is not directly reachable from the public internet (e.g. behind Cloudflare Tunnel or a trusted reverse proxy).
func ClientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if cfIP := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cfIP != "" {
			return cfIP
		}
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			first, _, _ := strings.Cut(xff, ",")
			if ip := strings.TrimSpace(first); ip != "" {
				return ip
			}
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}
