package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

func send(h http.Handler, addr string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.RemoteAddr = addr
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRateLimiterBlocksAfterLimit(t *testing.T) {
	h := NewRateLimiter(3, time.Minute).Limit(okHandler())

	for i := 1; i <= 3; i++ {
		if got := send(h, "1.2.3.4:5000").Code; got != http.StatusOK {
			t.Fatalf("request %d: got %d, want 200", i, got)
		}
	}

	rec := send(h, "1.2.3.4:5000")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("4th request: got %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("429 response is missing the Retry-After header")
	}
}

func TestRateLimiterSeparatesClients(t *testing.T) {
	h := NewRateLimiter(1, time.Minute).Limit(okHandler())

	if got := send(h, "1.1.1.1:1").Code; got != http.StatusOK {
		t.Fatalf("first client: got %d, want 200", got)
	}
	if got := send(h, "2.2.2.2:1").Code; got != http.StatusOK {
		t.Fatalf("second client: got %d, want 200", got)
	}
	// Same IP on a different port is still the same client.
	if got := send(h, "1.1.1.1:2").Code; got != http.StatusTooManyRequests {
		t.Fatalf("same IP again: got %d, want 429", got)
	}
}

func TestRateLimiterResetsAfterWindow(t *testing.T) {
	rl := NewRateLimiter(1, time.Minute)
	current := time.Now()
	rl.now = func() time.Time { return current }
	h := rl.Limit(okHandler())

	send(h, "9.9.9.9:1")
	if got := send(h, "9.9.9.9:1").Code; got != http.StatusTooManyRequests {
		t.Fatalf("over the limit: got %d, want 429", got)
	}

	current = current.Add(61 * time.Second)
	if got := send(h, "9.9.9.9:1").Code; got != http.StatusOK {
		t.Fatalf("after the window: got %d, want 200", got)
	}
}
