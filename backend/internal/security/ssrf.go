package security

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"net/url"
	"strings"
)

type bypassSSRFKey struct{}

// WithBypassSSRF allows mock unit tests to bypass SSRF check for local httptest servers
func WithBypassSSRF(ctx context.Context) context.Context {
	return context.WithValue(ctx, bypassSSRFKey{}, true)
}

// Private IP blocks according to RFC 1918, RFC 3927 (link-local), loopback, etc.
var privateIPBlocks []*net.IPNet

func init() {
	for _, cidr := range []string{
		"127.0.0.0/8",    // IPv4 loopback
		"10.0.0.0/8",     // RFC1918
		"172.16.0.0/12",  // RFC1918
		"192.168.0.0/16", // RFC1918
		"169.254.0.0/16", // RFC3927 Link-local
		"100.64.0.0/10",  // Carrier-grade NAT
		"0.0.0.0/8",      // Current network
		"::1/128",        // IPv6 loopback
		"fc00::/7",       // IPv6 Unique Local Address
		"fe80::/10",      // IPv6 Link-local
	} {
		_, block, err := net.ParseCIDR(cidr)
		if err == nil {
			privateIPBlocks = append(privateIPBlocks, block)
		}
	}
}

// ValidateURLAntiSSRF validates a target webhook URL in two layers:
// 1. Syntactic check (only http/https scheme, disallowed hostnames like metadata endpoints)
// 2. DNS Resolution & IP block check (no private, loopback, link-local, or cloud metadata IPs)
func ValidateURLAntiSSRF(ctx context.Context, rawURL string) error {
	if ctx != nil && ctx.Value(bypassSSRFKey{}) == true {
		return nil
	}

	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return fmt.Errorf("URL cannot be empty")
	}

	parsed, err := url.Parse(trimmed)
	if err != nil {
		return fmt.Errorf("invalid URL syntax: %w", err)
	}

	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("forbidden URL scheme '%s': only http and https are allowed", parsed.Scheme)
	}

	hostname := parsed.Hostname()
	if hostname == "" {
		return fmt.Errorf("missing hostname in URL")
	}

	lowerHost := strings.ToLower(hostname)

	// Block direct cloud metadata hostnames
	if lowerHost == "localhost" ||
		lowerHost == "169.254.169.254" ||
		lowerHost == "metadata.google.internal" ||
		lowerHost == "metadata" ||
		strings.HasSuffix(lowerHost, ".internal") ||
		strings.HasSuffix(lowerHost, ".local") {
		return fmt.Errorf("access to internal/metadata host '%s' is prohibited (SSRF protection)", hostname)
	}

	// Layer 2: DNS Resolution check
	ips, err := net.LookupIP(hostname)
	if err != nil {
		return fmt.Errorf("unable to resolve hostname '%s': %w", hostname, err)
	}

	for _, ip := range ips {
		if isPrivateOrRestrictedIP(ip) {
			return fmt.Errorf("hostname '%s' resolves to restricted IP %s (SSRF protection)", hostname, ip.String())
		}
	}

	return nil
}

func isPrivateOrRestrictedIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}

	for _, block := range privateIPBlocks {
		if block.Contains(ip) {
			return true
		}
	}
	return false
}

// MaskSecret masks sensitive URLs or API keys (e.g. Slack Webhooks, SMTP passwords)
func MaskSecret(secret string) string {
	if secret == "" {
		return ""
	}
	if len(secret) <= 12 {
		return "••••••••"
	}
	// For URLs (e.g. https://hooks.slack.com/services/T00/B00/SECRET)
	if strings.HasPrefix(secret, "http://") || strings.HasPrefix(secret, "https://") {
		parts := strings.Split(secret, "/")
		if len(parts) > 3 {
			// Keep host and mask the path secret
			path := parts[len(parts)-1]
			if len(path) > 4 {
				parts[len(parts)-1] = path[:2] + "••••••••"
			}
			return strings.Join(parts, "/")
		}
	}
	return secret[:4] + "••••••••" + secret[len(secret)-4:]
}

// ComputeHMACSHA256 returns "sha256=" + hex(HMAC-SHA256(secret, payload))
func ComputeHMACSHA256(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}
