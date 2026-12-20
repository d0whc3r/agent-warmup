package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/d0whc3r/agent-warmup/internal/config"
	"github.com/d0whc3r/agent-warmup/internal/domain"
)

func TestWebSettings(t *testing.T) {
	s := setup(t, nil)
	a := app{paths: s.Paths}
	handler := a.webHandler("localhost", "test")
	const origin = "http://localhost"
	for _, id := range domain.ProviderIDs {
		cfg, err := config.Load(s.Paths)
		if err != nil {
			t.Fatal(err)
		}
		before := cfg.Providers[id]
		after := domain.ProviderConfig{Enabled: !before.Enabled, Binary: "/bin/example", Model: "example", WorkStart: 7, WorkEnd: 17, WeeklyStopPercent: 70}
		save := func(from string, edit, want domain.ProviderConfig, code int) {
			t.Helper()
			data, err := json.Marshal(map[string]domain.ProviderConfig{"Before": before, "After": edit})
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, origin+"/api/save?id="+string(id), bytes.NewReader(data))
			req.Header.Set("Authorization", "Bearer test")
			req.Header.Set("Origin", from)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != code {
				t.Fatalf("%s: %d %s", id, w.Code, w.Body.String())
			}
			got, err := config.Load(s.Paths)
			if err != nil || got.Providers[id] != want {
				t.Fatalf("%s: %+v, %v", id, got, err)
			}
		}
		invalid := after
		invalid.WorkEnd = invalid.WorkStart
		save(origin, invalid, before, http.StatusBadRequest)
		save("https://example.org", after, before, http.StatusForbidden)
		save(origin, after, after, http.StatusOK)
		save(origin, before, after, http.StatusBadRequest)
	}
}

func TestWebAccess(t *testing.T) {
	a := app{paths: setup(t, nil).Paths}
	h := a.webHandler("localhost", "test")
	for _, tc := range []struct {
		url, auth string
		code      int
	}{
		{"http://localhost/", "", http.StatusOK},
		{"http://localhost/api/status", "", http.StatusForbidden},
		{"http://other/api/status", "Bearer test", http.StatusForbidden},
		{"http://localhost/api/status", "Bearer test", http.StatusOK},
	} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.url, nil)
		r.Header.Set("Authorization", tc.auth)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Fatalf("%s: %d %s", tc.url, w.Code, w.Body.String())
		}
	}
}
