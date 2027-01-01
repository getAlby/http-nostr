package nostr

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"
)

// a public DNS name: dot-separated labels ending in an alphabetic TLD, which
// rules out IP addresses, localhost and single-label cluster service names
var publicDomainRegex = regexp.MustCompile(`^([a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,63}$`)

var internalDomainSuffixRegex = regexp.MustCompile(`(?i)\.(local|localhost|internal|svc|cluster\.local|svc\.cluster\.local)$`)

// validateWebhookURL only allows https URLs to public domains, so webhooks
// cannot be used to send requests to internal services (SSRF). Trusted
// internal webhook prefixes (our own services) are allowed as configured.
func (svc *Service) validateWebhookURL(webhookURL string) error {
	u, err := url.Parse(webhookURL)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidWebhookURL, err)
	}
	if u.User != nil {
		return fmt.Errorf("%w: credentials are not allowed", ErrInvalidWebhookURL)
	}

	if svc.isTrustedWebhookURL(u) {
		return nil
	}

	if u.Scheme != "https" {
		return fmt.Errorf("%w: scheme must be https", ErrInvalidWebhookURL)
	}
	host := u.Hostname()
	if !publicDomainRegex.MatchString(host) || internalDomainSuffixRegex.MatchString(host) {
		return fmt.Errorf("%w: %q is not a public domain", ErrInvalidWebhookURL, host)
	}
	return nil
}

func (svc *Service) isTrustedWebhookURL(u *url.URL) bool {
	// reject dot segments (also percent-encoded ones) that could escape the prefix
	if u.Path != path.Clean(u.Path) || strings.Contains(strings.ToLower(u.RawPath), "%2e") {
		return false
	}
	for _, prefix := range svc.Cfg.TrustedWebhookURLPrefixes {
		p, err := url.Parse(strings.TrimSpace(prefix))
		if err != nil || p.Scheme == "" || p.Host == "" {
			continue
		}
		if u.Scheme == p.Scheme && strings.EqualFold(u.Host, p.Host) && strings.HasPrefix(u.Path, p.Path) {
			return true
		}
	}
	return false
}
