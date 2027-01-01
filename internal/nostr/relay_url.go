package nostr

import (
	"fmt"
	"net/url"
	"strings"
)

// validateRelayURL only allows ws(s) URLs to allowlisted relay hosts, so
// client-supplied relay URLs cannot be used to reach other hosts (SSRF).
// Hosts of the default relays are always allowed.
func (svc *Service) validateRelayURL(relayURL string) error {
	u, err := url.Parse(relayURL)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidRelayURL, err)
	}
	if u.Scheme != "ws" && u.Scheme != "wss" {
		return fmt.Errorf("%w: scheme must be ws or wss", ErrInvalidRelayURL)
	}
	if u.User != nil {
		return fmt.Errorf("%w: credentials are not allowed", ErrInvalidRelayURL)
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("%w: missing host", ErrInvalidRelayURL)
	}

	if svc.Cfg.AllowAnyRelay || svc.isAllowedRelayHost(host) {
		return nil
	}

	return fmt.Errorf("%w: relay host %s is not allowed", ErrInvalidRelayURL, host)
}

func (svc *Service) isAllowedRelayHost(host string) bool {
	for _, allowedHost := range svc.Cfg.AllowedRelayHosts {
		if strings.EqualFold(strings.TrimSpace(allowedHost), host) {
			return true
		}
	}
	for _, defaultURL := range svc.Cfg.DefaultRelayURLs {
		u, err := url.Parse(defaultURL)
		if err == nil && strings.EqualFold(u.Hostname(), host) {
			return true
		}
	}
	return false
}
