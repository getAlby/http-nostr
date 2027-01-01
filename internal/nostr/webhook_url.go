package nostr

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"syscall"
	"time"
)

const webhookTimeout = 10 * time.Second

var errNonPublicAddress = errors.New("destination is not a public address")

// non-public ranges not covered by the net.IP helpers used in isPublicIP
var nonPublicNets = mustParseCIDRs(
	"0.0.0.0/8",      // "this" network
	"100.64.0.0/10",  // carrier-grade NAT
	"192.0.0.0/24",   // IETF protocol assignments
	"198.18.0.0/15",  // benchmarking
	"240.0.0.0/4",    // reserved, incl. broadcast
	"64:ff9b::/96",   // NAT64, can map to internal IPv4 addresses
	"64:ff9b:1::/48", // local-use NAT64
	"2001:db8::/32",  // documentation
)

// publicWebhookClient refuses to connect to non-public IPs, so public domain
// names that resolve to internal addresses are blocked. Redirects are not
// followed.
var publicWebhookClient = &http.Client{
	Timeout: webhookTimeout,
	Transport: &http.Transport{
		Proxy: nil,
		DialContext: (&net.Dialer{
			Timeout: webhookTimeout,
			Control: blockNonPublicAddress,
		}).DialContext,
		TLSHandshakeTimeout: webhookTimeout,
	},
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

var trustedWebhookClient = &http.Client{
	Timeout: webhookTimeout,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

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

// webhookClient expects a url that passed validateWebhookURL
func (svc *Service) webhookClient(webhookURL string) *http.Client {
	u, err := url.Parse(webhookURL)
	if err == nil && svc.isTrustedWebhookURL(u) {
		return trustedWebhookClient
	}
	return publicWebhookClient
}

func blockNonPublicAddress(network, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil || !isPublicIP(ip) {
		return fmt.Errorf("%w: %s", errNonPublicAddress, host)
	}
	return nil
}

func isPublicIP(ip net.IP) bool {
	if ip.IsUnspecified() ||
		ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() ||
		ip.IsMulticast() {
		return false
	}
	for _, n := range nonPublicNets {
		if n.Contains(ip) {
			return false
		}
	}
	return true
}

func mustParseCIDRs(cidrs ...string) []*net.IPNet {
	nets := make([]*net.IPNet, 0, len(cidrs))
	for _, cidr := range cidrs {
		_, n, err := net.ParseCIDR(cidr)
		if err != nil {
			panic(err)
		}
		nets = append(nets, n)
	}
	return nets
}
