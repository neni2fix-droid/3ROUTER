package control

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nenifix/opentrinity/internal/config"
	"github.com/nenifix/opentrinity/internal/database"
)

func TestControlHandlerRoutesAndHostValidation(t *testing.T) {
	paths := config.PathsFromRoot(t.TempDir())
	if err := paths.Ensure(); err != nil {
		t.Fatal(err)
	}
	store, err := database.Open(paths.DB)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.CreateGeneration("model_list: []"); err != nil {
		t.Fatal(err)
	}

	h := newHandler(paths, store)

	// Host validation rejects non-loopback hosts.
	reqBad := httptest.NewRequest(http.MethodGet, "/health", nil)
	reqBad.Host = "evil.example:8369"
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusMisdirectedRequest {
		t.Fatalf("bad host status=%d want=421", recBad.Code)
	}

	// /health returns 200 and security headers.
	reqHealth := httptest.NewRequest(http.MethodGet, "/health", nil)
	reqHealth.Host = "127.0.0.1:8369"
	recHealth := httptest.NewRecorder()
	h.ServeHTTP(recHealth, reqHealth)
	if recHealth.Code != http.StatusOK || !strings.Contains(recHealth.Body.String(), `"ok"`) {
		t.Fatalf("health status=%d body=%s", recHealth.Code, recHealth.Body.String())
	}
	if recHealth.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing nosniff header")
	}

	// /api/v1/generations lists persisted generations without YAML/secrets.
	reqGen := httptest.NewRequest(http.MethodGet, "/api/v1/generations", nil)
	reqGen.Host = "127.0.0.1:8369"
	recGen := httptest.NewRecorder()
	h.ServeHTTP(recGen, reqGen)
	if recGen.Code != http.StatusOK || !strings.Contains(recGen.Body.String(), `"id":1`) {
		t.Fatalf("generations status=%d body=%s", recGen.Code, recGen.Body.String())
	}
}
