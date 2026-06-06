package store

import (
	"context"
	"encoding/json"

	"github.com/Yanis897349/trace/apps/api/internal/core"
)

func (s *Store) SaveQuestionRun(ctx context.Context, run core.QuestionRun) (core.QuestionRun, error) {
	if run.ID == "" {
		run.ID = core.NewID()
	}
	if run.CreatedAt.IsZero() {
		run.CreatedAt = now()
	}
	citations, _ := json.Marshal(run.Citations)
	latency, _ := json.Marshal(run.Latency)
	_, err := s.db.ExecContext(ctx, `INSERT INTO question_runs
		(id, question, answer, citations_json, latency_json, created_at, created_by)
		VALUES (?, ?, ?, ?, ?, ?, 'local')`,
		run.ID, run.Question, run.Answer, string(citations), string(latency), run.CreatedAt.Format(timeFormat))
	return run, err
}
