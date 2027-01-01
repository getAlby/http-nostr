package nostr

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/test-go/testify/assert"
)

func newWebhookTestService() *Service {
	svc := newAllowlistTestService()
	svc.Cfg.TrustedWebhookURLPrefixes = []string{"http://internal-api/webhooks/"}
	return svc
}

func TestValidateWebhookURL(t *testing.T) {
	svc := newWebhookTestService()

	for _, webhookURL := range []string{
		"https://example.com/hook",
		"https://hooks.example.org/nwc?id=1",
		"https://sub.example.co.uk:8443/hook",
		"http://internal-api/webhooks/abc123",
	} {
		assert.NoError(t, svc.validateWebhookURL(webhookURL), webhookURL)
	}

	for _, webhookURL := range []string{
		"http://example.com/hook",
		"https://user:pass@example.com/hook",
		"https://127.0.0.1:3000/x",
		"https://[::1]:3000/x",
		"https://10.0.0.5:8080/admin",
		"https://localhost/hook",
		"https://internal-api/admin",
		"http://internal-api/admin",
		"http://internal-api/webhooks/../admin",
		"http://internal-api/webhooks/%2e%2e/admin",
		"http://internal-api:8080/webhooks/abc123",
		"https://kubernetes.default.svc/api",
		"https://internal-api.default.svc.cluster.local/admin",
		"https://metadata.google.internal/computeMetadata/v1",
		"https://example.com\x00/hook",
		"gopher://example.com",
		"",
	} {
		err := svc.validateWebhookURL(webhookURL)
		assert.True(t, errors.Is(err, ErrInvalidWebhookURL), "expected %q to be rejected, got %v", webhookURL, err)
	}
}

func TestPostEventToWebhookRejectsInvalidURL(t *testing.T) {
	svc := newWebhookTestService()

	err := svc.postEventToWebhook(nil, "http://127.0.0.1:9/w")
	assert.True(t, errors.Is(err, ErrInvalidWebhookURL), "expected ErrInvalidWebhookURL, got %v", err)
}

func TestWebhookClient(t *testing.T) {
	svc := newWebhookTestService()

	assert.Equal(t, trustedWebhookClient, svc.webhookClient("http://internal-api/webhooks/abc123"))
	assert.Equal(t, publicWebhookClient, svc.webhookClient("https://example.com/hook"))
}

func TestIsPublicIP(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "::1", "10.0.0.5", "172.16.0.1", "192.168.1.1", "169.254.169.254", "100.64.0.1", "0.0.0.0", "::ffff:10.0.0.1", "fd00::1", "64:ff9b::a00:1"} {
		assert.False(t, isPublicIP(net.ParseIP(ip)), ip)
	}
	for _, ip := range []string{"1.1.1.1", "8.8.8.8", "2606:4700:4700::1111"} {
		assert.True(t, isPublicIP(net.ParseIP(ip)), ip)
	}
}

// a public domain name can still resolve to an internal address; the dialer
// must refuse the connection based on the resolved IP
func TestPublicWebhookClientBlocksNonPublicAddresses(t *testing.T) {
	hit := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = true
	}))
	defer server.Close()

	_, err := publicWebhookClient.Post(server.URL, "application/json", nil)
	assert.True(t, errors.Is(err, errNonPublicAddress), "expected errNonPublicAddress, got %v", err)
	assert.False(t, hit, "request reached the loopback server")
}
