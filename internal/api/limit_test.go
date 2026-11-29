package api

import (
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestPerIPRateLimitIgnoresForwardedHeaders(t *testing.T) {
	s, err := New(Options{Store: apiStore(t, nil), Network: "testnet", RateLimit: 1})
	if err != nil {
		t.Fatal(err)
	}
	request := func(remote, forwarded string) int {
		r := httptest.NewRequest("GET", "/v1/stats", nil)
		r.RemoteAddr = remote
		r.Header.Set("X-Forwarded-For", forwarded)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code == 429 && w.Header().Get("Retry-After") == "" {
			t.Fatal("missing retry time")
		}
		return w.Code
	}
	// First request from 192.0.2.1:123 should succeed (1/1 allowance).
	if request("192.0.2.1:123", "") != 200 {
		t.Fatal("first request from IP should succeed")
	}
	// Second request from same IP should be rate limited (1 request per minute).
	if request("192.0.2.1:456", "198.51.100.1") != 429 {
		t.Fatal("second request from same IP should be rate limited")
	}
	// Third request from a different IP should succeed.
	if request("192.0.2.2:123", "") != 200 {
		t.Fatal("request from different IP should succeed")
	}
}

func TestRateLimitHeadersReportLimitRemainingAndReset(t *testing.T) {
	s, err := New(Options{Store: apiStore(t, nil), Network: "testnet", RateLimit: 12})
	if err != nil {
		t.Fatal(err)
	}
	for i, wantRemaining := range []string{"11", "10"} {
		r := httptest.NewRequest("GET", "/v1/stats", nil)
		r.RemoteAddr = "192.0.2.9:1"
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("request %d: status %d", i, w.Code)
		}
		h := w.Header()
		if h.Get("RateLimit-Limit") != "12" || h.Get("RateLimit-Remaining") != wantRemaining {
			t.Fatalf("request %d: limit %q remaining %q, want 12 and %s", i, h.Get("RateLimit-Limit"), h.Get("RateLimit-Remaining"), wantRemaining)
		}
		reset, err := strconv.Atoi(h.Get("RateLimit-Reset"))
		if err != nil || reset < 0 || reset > 60 {
			t.Fatalf("request %d: RateLimit-Reset %q, want whole seconds in 0..60", i, h.Get("RateLimit-Reset"))
		}
	}
}

func TestNoRateLimitHeadersWhenOff(t *testing.T) {
	s, err := New(Options{Store: apiStore(t, nil), Network: "testnet"})
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/v1/stats", nil))
	if w.Header().Get("RateLimit-Limit") != "" {
		t.Fatalf("RateLimit-Limit = %q with --rate-limit 0", w.Header().Get("RateLimit-Limit"))
	}
}
