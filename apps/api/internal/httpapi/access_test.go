package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Yanis897349/trace/apps/api/internal/config"
	"github.com/Yanis897349/trace/apps/api/internal/provider"
	"github.com/Yanis897349/trace/apps/api/internal/vector"
)

func TestLocalAccess(t *testing.T) {
	for _, tt := range []struct {
		method, host, origin, customOrigin string
		want                               int
	}{
		{"GET", "127.0.0.1:8080", "", "", 200},
		{"OPTIONS", "localhost:8080", "http://localhost:3000", "", 204},
		{"POST", "127.0.0.1:8080", "http://127.0.0.1:3000", "", 200},
		{"DELETE", "127.0.0.1:8080", "https://other.example", "", 403},
		{"POST", "localhost:8080", "null", "", 403},
		{"GET", "other.example:8080", "", "", 403},
		{"GET", "localhost:8080", "http://localhost:3000", "http://localhost:8000", 403},
		{"POST", "[::1]:8080", "http://localhost:8000", "http://localhost:8000", 200},
	} {
		cfg := config.Config{HTTPAddr: "127.0.0.1:8080", WebOrigin: tt.customOrigin}
		handler := localAccess(cfg, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }))
		req := httptest.NewRequest(tt.method, "/", nil)
		req.Host = tt.host
		req.Header.Set("Origin", tt.origin)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		allowed := w.Header().Get("Access-Control-Allow-Origin")
		if w.Code != tt.want || (tt.want == 403 && allowed != "") || (tt.want != 403 && allowed != tt.origin) || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%+v: status %d, headers %v", tt, w.Code, w.Header())
		}
	}
}

func TestInvalidRequestsFailBeforeModelWork(t *testing.T) {
	api, _ := testServer(t, provider.Fake{}, vector.NewMemory())
	for _, tt := range []struct {
		path, body string
		status     int
	}{
		{"/api/questions", `{"question":"a"}{}`, 400},
		{"/api/questions", `{"question":"a","strategy":"other"}`, 400},
		{"/api/questions", `{"question":"a","topK":500}`, 400},
		{"/api/questions", `{"question":"` + strings.Repeat("a", 1<<20) + `"}`, 413},
		{"/api/evals/datasets", `{"cases":[]}`, 400},
		{"/api/evals/datasets", `{"cases":[{"question":" "}]}`, 400},
		{"/api/evals/runs", `{"datasetId":"unknown","strategy":"invalid"}`, 400},
		{"/api/evals/runs", `{"datasetId":"unknown","topK":-1}`, 400},
	} {
		w := httptest.NewRecorder()
		api.ServeHTTP(w, httptest.NewRequest("POST", tt.path, strings.NewReader(tt.body)))
		if w.Code != tt.status {
			t.Errorf("%s returned %d, want %d", tt.path, w.Code, tt.status)
		}
	}
}
