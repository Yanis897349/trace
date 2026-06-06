package httpapi

import (
	"net/http"

	"github.com/Yanis897349/trace/apps/api/internal/rag"
)

func (s *Server) askQuestion(w http.ResponseWriter, r *http.Request) {
	var req rag.AskRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	run, err := s.rag.Ask(r.Context(), req)
	if err != nil {
		writeError(w, statusFor(err), err)
		return
	}
	writeJSON(w, http.StatusOK, run)
}
