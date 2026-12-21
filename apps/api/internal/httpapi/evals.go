package httpapi

import (
	"net/http"

	"github.com/Yanis897349/trace/apps/api/internal/core"
)

func (s *Server) createEvalDataset(w http.ResponseWriter, r *http.Request) {
	var dataset core.EvalDataset
	if err := readJSON(w, r, &dataset); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	if dataset.Name == "" {
		dataset.Name = "Untitled dataset"
	}
	created, err := s.eval.CreateDataset(r.Context(), dataset)
	if err != nil {
		s.writeError(w, statusFor(err), err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) runEval(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DatasetID string                `json:"datasetId"`
		Strategy  core.ChunkingStrategy `json:"strategy"`
		TopK      int                   `json:"topK"`
	}
	if err := readJSON(w, r, &req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	run, err := s.eval.Run(r.Context(), req.DatasetID, req.Strategy, req.TopK)
	if err != nil {
		s.writeError(w, statusFor(err), err)
		return
	}
	writeJSON(w, http.StatusCreated, run)
}

func (s *Server) listEvalRuns(w http.ResponseWriter, r *http.Request) {
	runs, err := s.eval.ListRuns(r.Context())
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"runs": runs})
}

func (s *Server) getEvalRun(w http.ResponseWriter, r *http.Request) {
	run, err := s.eval.GetRun(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, statusFor(err), err)
		return
	}
	writeJSON(w, http.StatusOK, run)
}
