package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/Yanis897349/trace/apps/api/internal/config"
	"github.com/Yanis897349/trace/apps/api/internal/core"
	"github.com/Yanis897349/trace/apps/api/internal/eval"
	"github.com/Yanis897349/trace/apps/api/internal/ingest"
	"github.com/Yanis897349/trace/apps/api/internal/provider"
	"github.com/Yanis897349/trace/apps/api/internal/rag"
	"github.com/Yanis897349/trace/apps/api/internal/store"
	"github.com/Yanis897349/trace/apps/api/internal/vector"
)

type Dependencies struct {
	Config config.Config
	Logger *slog.Logger
	Store  *store.Store
	Models provider.Client
	Vector vector.Store
}

type Server struct {
	logger *slog.Logger
	store  *store.Store
	ingest ingest.Service
	rag    rag.Service
	eval   eval.Service
}

func New(deps Dependencies) http.Handler {
	s := &Server{
		logger: deps.Logger,
		store:  deps.Store,
	}
	s.ingest = ingest.Service{DataDir: deps.Config.DataDir, Store: deps.Store, Models: deps.Models, Vector: deps.Vector}
	s.rag = rag.Service{Store: deps.Store, Models: deps.Models, Vector: deps.Vector, Model: deps.Config.ChatModel}
	s.eval = eval.Service{Store: deps.Store, RAG: s.rag, Judge: deps.Models, JudgeModel: deps.Config.EvalModel}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("POST /api/documents", s.uploadDocument)
	mux.HandleFunc("GET /api/documents", s.listDocuments)
	mux.HandleFunc("GET /api/documents/{id}", s.getDocument)
	mux.HandleFunc("DELETE /api/documents/{id}", s.deleteDocument)
	mux.HandleFunc("POST /api/questions", s.askQuestion)
	mux.HandleFunc("POST /api/evals/datasets", s.createEvalDataset)
	mux.HandleFunc("POST /api/evals/runs", s.runEval)
	mux.HandleFunc("GET /api/evals/runs", s.listEvalRuns)
	mux.HandleFunc("GET /api/evals/runs/{id}", s.getEvalRun)
	return recoverer(localAccess(deps.Config, mux))
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		if err != nil {
			return err
		}
		return core.InvalidInput("expected one JSON value")
	}
	return nil
}

func (s *Server) writeError(w http.ResponseWriter, status int, err error) {
	var large *http.MaxBytesError
	if errors.As(err, &large) {
		status = http.StatusRequestEntityTooLarge
	}
	message := err.Error()
	if status >= 500 {
		s.logger.Error("request failed", "error", err)
		message = "Request failed. Check the Trace API log."
	}
	writeJSON(w, status, map[string]string{"error": message})
}

func statusFor(err error) int {
	if errors.Is(err, store.ErrNotFound) {
		return http.StatusNotFound
	}
	if errors.Is(err, core.ErrInvalidInput) {
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

func localAccess(cfg config.Config, next http.Handler) http.Handler {
	bind, _, _ := net.SplitHostPort(cfg.HTTPAddr)
	ip := net.ParseIP(bind)
	loopback := bind == "localhost" || ip.IsLoopback()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Add("Vary", "Origin")
		if loopback {
			host, _, err := net.SplitHostPort(r.Host)
			if err != nil {
				host = strings.Trim(r.Host, "[]")
			}
			if host != "localhost" && !net.ParseIP(host).IsLoopback() {
				http.Error(w, "invalid host", http.StatusForbidden)
				return
			}
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			allowed := origin == cfg.WebOrigin
			if cfg.WebOrigin == "" {
				allowed = origin == "http://localhost:3000" || origin == "http://127.0.0.1:3000"
			}
			if !allowed {
				http.Error(w, "origin not allowed", http.StatusForbidden)
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET,POST,DELETE,OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "internal server error"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}
