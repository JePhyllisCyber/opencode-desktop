// Package ssrf provides host-validation helpers to prevent Server-Side Request
// Forgery: outbound requests that carry credentials (a proxy API key) or whose
// bodies flow into an LLM context (the fetch tool) must not reach loopback,
// link-local / cloud-metadata, or (optionally) private addresses.
package ssrf

import (
	"net"
)

// IsBlockedHost reports whether a host must be refused for an outbound request.
//
// Always blocked: loopback, link-local unicast (169.254.0.0/16 — includes the
// cloud metadata endpoint 169.254.169.254), and unspecified addresses. When
// blockPrivate is true, RFC1918 private ranges are also blocked.
//
// A hostname is resolved via the system resolver; an unresolvable host is NOT
// blocked (the caller lets the real request proceed so a clear connection error
// surfaces rather than a generic "blocked"). DNS-rebinding — where the resolver
// returns a safe IP at validation time but a different (internal) IP at dial
// time — must be closed separately by re-checking the resolved IP inside a
// custom Transport.DialContext (see IsBlockedAddr).
func IsBlockedHost(host string, blockPrivate bool) (bool, string) {
	if host == "localhost" {
		return true, "host is loopback (localhost)"
	}
	if ip := net.ParseIP(host); ip != nil {
		return ipBlocked(ip, blockPrivate)
	}
	ips, err := net.LookupIP(host)
	if err != nil || len(ips) == 0 {
		return false, ""
	}
	for _, ip := range ips {
		if blocked, reason := ipBlocked(ip, blockPrivate); blocked {
			return blocked, reason
		}
	}
	return false, ""
}

// IsBlockedAddr validates a "host:port" dial address (the form net.DialContext
// receives). Used inside a custom Transport.DialContext to re-check the address
// actually being dialed, defeating DNS rebinding.
func IsBlockedAddr(addr string, blockPrivate bool) (bool, string) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	return IsBlockedHost(host, blockPrivate)
}

func ipBlocked(ip net.IP, blockPrivate bool) (bool, string) {
	if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() {
		return true, "host resolves to a loopback / link-local / unspecified address"
	}
	if blockPrivate && ip.IsPrivate() {
		return true, "host resolves to a private address"
	}
	return false, ""
}
