package stats

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lsy223622/BloGo/internal/requestmeta"
)

func TestServeHandlerHonorsTrustedProxies(t *testing.T) {
	h, store, c, _ := apiFixture(t)
	c.Stats.Details.Enabled = true
	c.Server.TrustedProxies = []string{"127.0.0.1", "10.0.0.0/24"}
	wrapped, err := newServeHandler(c, h)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/api/events", strings.NewReader(eventBody("f", "post:a", "")))
	req.RemoteAddr = "127.0.0.1:4321"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", "203.0.113.42, 10.0.0.5")
	rec := httptest.NewRecorder()
	wrapped.ServeHTTP(rec, req)
	if rec.Code != 204 {
		t.Fatalf("unexpected status %d: %s", rec.Code, rec.Body.String())
	}
	var ip string
	if err := store.db.QueryRow("SELECT ip FROM event_details WHERE event_id=?", strings.Repeat("f", 32)).Scan(&ip); err != nil {
		t.Fatal(err)
	}
	if ip != "203.0.113.42" {
		t.Fatalf("got recorded ip %q, want 203.0.113.42", ip)
	}

	var seen string
	spy, err := newServeHandler(c, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = requestmeta.ClientIP(r).String()
	}))
	if err != nil {
		t.Fatal(err)
	}
	r2 := httptest.NewRequest("POST", "/api/events", nil)
	r2.RemoteAddr = "127.0.0.1:4321"
	r2.Header.Set("X-Forwarded-For", "203.0.113.42, 10.0.0.5")
	spy.ServeHTTP(httptest.NewRecorder(), r2)
	if seen != "203.0.113.42" {
		t.Fatalf("got client ip %q, want 203.0.113.42", seen)
	}

	c.Stats.ListenAddr = "127.0.0.1:0"
	c.Stats.ManifestPath = t.TempDir() + "/missing.json"
	if err := Serve(context.Background(), c, nil); err == nil {
		t.Fatal("expected error for missing manifest")
	}
}
