package classify

import (
	"net"
	"regexp"
	"strings"
)

// IPClassification describes the risk level of an IP address found in commits.
type IPClassification string

const (
	// IPPublic means the address is globally routable — a genuine leak.
	IPPublic IPClassification = "public"
	// IPPrivate means the address is private/loopback/link-local — low risk.
	IPPrivate IPClassification = "private"
)

var (
	// ipv4Re matches dotted-quad candidates; net.ParseIP validates the octets.
	ipv4Re = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
	// ipv6Re matches runs of hex digits and colons (incl. "::" compression);
	// net.ParseIP rejects anything that is not a real IPv6 address.
	ipv6Re = regexp.MustCompile(`[0-9A-Fa-f:]{2,}`)
)

// ExtractIPs returns all unique, valid IP addresses found in text, in
// canonical form. Both IPv4 and IPv6 are recognised.
func ExtractIPs(text string) []string {
	var out []string
	seen := make(map[string]bool)

	add := func(candidate string) {
		ip := net.ParseIP(candidate)
		if ip == nil {
			return
		}
		canon := ip.String()
		if !seen[canon] {
			seen[canon] = true
			out = append(out, canon)
		}
	}

	for _, c := range ipv4Re.FindAllString(text, -1) {
		add(c)
	}
	for _, c := range ipv6Re.FindAllString(text, -1) {
		// A real IPv6 address always contains a colon; this skips bare
		// hex tokens (commit SHAs, hex literals, …).
		if strings.Contains(c, ":") {
			add(c)
		}
	}
	return out
}

// ClassifyIP reports whether an IP address is publicly routable (a leak) or
// belongs to a private/reserved range (low risk).
func ClassifyIP(addr string) IPClassification {
	ip := net.ParseIP(addr)
	if ip == nil {
		return IPPrivate
	}
	if ip.IsPrivate() || ip.IsLoopback() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() {
		return IPPrivate
	}
	return IPPublic
}

// IPLabel returns a short human-readable label for an IP classification.
func IPLabel(c IPClassification) string {
	switch c {
	case IPPublic:
		return "⚠  public"
	default:
		return "private"
	}
}
