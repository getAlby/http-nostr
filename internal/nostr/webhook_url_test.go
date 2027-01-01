package nostr

import (
	"errors"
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
