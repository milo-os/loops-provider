package loops

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// countingServer answers every request with success and counts them.
func countingServer(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var n atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n.Add(1)
		_, _ = w.Write([]byte(`{"success":true}`))
	}))
	t.Cleanup(server.Close)
	return server, &n
}

// The default keeps the client under Loops' 10 requests a second.
func TestNewSDK_DefaultsBelowLoopsRateLimit(t *testing.T) {
	c, err := NewSDK("test-api-key")
	if err != nil {
		t.Fatalf("NewSDK() error = %v", err)
	}
	if got := float64(c.limiter.Limit()); got != DefaultRequestsPerSecond || got >= 10 {
		t.Errorf("limit = %v requests a second, want %v, under Loops' 10", got, DefaultRequestsPerSecond)
	}
	if got := c.limiter.Burst(); got != 1 {
		t.Errorf("burst = %d, want 1, so requests never bunch up past the limit", got)
	}
}

// Requests from many goroutines, as the contact and membership controllers make, share one limit.
func TestClient_RequestsFromManyCallersShareTheLimit(t *testing.T) {
	server, n := countingServer(t)
	const rps, requests = 20, 10
	c, err := NewSDK("test-api-key", WithBaseURL(server.URL), WithRequestsPerSecond(rps))
	if err != nil {
		t.Fatalf("NewSDK() error = %v", err)
	}

	start := time.Now()
	var wg sync.WaitGroup
	for range requests {
		wg.Go(func() {
			if _, err := c.UpsertContact(context.Background(), ContactRequest{Email: "a@example.com"}); err != nil {
				t.Errorf("UpsertContact() error = %v", err)
			}
		})
	}
	wg.Wait()

	// The first request goes at once; each later one waits 1/rps.
	if elapsed, least := time.Since(start), time.Duration(requests-1)*time.Second/rps; elapsed < least*9/10 {
		t.Errorf("%d requests took %v, want at least %v at %d a second", requests, elapsed, least, rps)
	}
	if got := n.Load(); got != requests {
		t.Errorf("server received %d requests, want %d", got, requests)
	}
}

// A caller whose context ends while waiting for its turn gets an error and sends nothing.
func TestClient_ContextEndsWhileWaitingForTheLimit(t *testing.T) {
	server, n := countingServer(t)
	c, err := NewSDK("test-api-key", WithBaseURL(server.URL), WithRequestsPerSecond(0.5))
	if err != nil {
		t.Fatalf("NewSDK() error = %v", err)
	}
	if _, err := c.UpsertContact(context.Background(), ContactRequest{Email: "a@example.com"}); err != nil {
		t.Fatalf("first UpsertContact() error = %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := c.UpsertContact(ctx, ContactRequest{Email: "a@example.com"}); err == nil {
		t.Fatal("UpsertContact() succeeded, want an error: its context ends before its turn")
	}
	if got := n.Load(); got != 1 {
		t.Errorf("server received %d requests, want 1: the waiting call must not be sent", got)
	}
}
