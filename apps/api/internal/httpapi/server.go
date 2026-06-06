package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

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
	cfg    config.Config
	logger *slog.Logger
	store  *store.Store
	ingest ingest.Service
	rag    rag.Service
	eval   eval.Service
}

func New(deps Dependencies) http.Handler {
	s := &Server{
		cfg:    deps.Config,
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
	return recoverer(cors(mux))
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func readJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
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

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,DELETE,OPTIONS")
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
