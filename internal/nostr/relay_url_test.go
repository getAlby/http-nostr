package nostr

import (
	"context"
	"errors"
	"testing"

	"github.com/test-go/testify/assert"
)

func newAllowlistTestService() *Service {
	svc := newTestService(context.Background())
	svc.Cfg.AllowAnyRelay = false
	svc.Cfg.AllowedRelayHosts = []string{"relay.getalby.com", "relay2.getalby.com", "relay.getalbypro.com", "relay.coinos.io", "relay-nwc.rizful.com"}
	return svc
}

func TestValidateRelayURLAllowlist(t *testing.T) {
	svc := newAllowlistTestService()

	allowed := []string{
		"wss://relay.getalby.com",
		"wss://relay.getalby.com/v1",
		"wss://RELAY2.getalby.com/v1",
		"wss://relay.getalbypro.com/blitz",
		"wss://relay.coinos.io",
		"wss://relay-nwc.rizful.com/v1",
	}
	for _, relayURL := range allowed {
		assert.NoError(t, svc.validateRelayURL(relayURL), relayURL)
	}

	rejected := []string{
		"wss://relay.damus.io",
		"wss://relay.getalby.com.attacker.example",
		"wss://evil-relay.getalby.com",
		"ws://127.0.0.1:5432",
		"ws://internal-api:80",
		"ws://169.254.169.254/latest/meta-data",
		"https://relay.getalby.com",
		"gopher://relay.getalby.com",
		"wss://user:pass@relay.getalby.com",
		"ws://",
	}
	for _, relayURL := range rejected {
		err := svc.validateRelayURL(relayURL)
		assert.True(t, errors.Is(err, ErrInvalidRelayURL), "expected %s to be rejected, got %v", relayURL, err)
	}
}

func TestValidateRelayURLAllowsDefaultRelayHosts(t *testing.T) {
	svc := newAllowlistTestService()
	svc.Cfg.AllowedRelayHosts = nil
	svc.Cfg.DefaultRelayURLs = []string{"wss://relay.example.com/v1"}

	assert.NoError(t, svc.validateRelayURL("wss://relay.example.com"))
	assert.True(t, errors.Is(svc.validateRelayURL("wss://relay.getalby.com"), ErrInvalidRelayURL))
}

func TestValidateRelayURLAllowAnyRelay(t *testing.T) {
	svc := newTestService(context.Background())

	assert.NoError(t, svc.validateRelayURL("ws://127.0.0.1:1"))
	assert.True(t, errors.Is(svc.validateRelayURL("http://127.0.0.1:1"), ErrInvalidRelayURL))
}

func TestGetRelayConnectionRejectsRelayNotInAllowlist(t *testing.T) {
	svc := newAllowlistTestService()

	_, err := svc.getRelayConnection(context.Background(), testUnreachableRelay)
	assert.True(t, errors.Is(err, ErrInvalidRelayURL), "expected ErrInvalidRelayURL, got %v", err)
}
