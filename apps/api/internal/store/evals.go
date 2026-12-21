package store

import (
	"context"
	"encoding/json"

	"github.com/Yanis897349/trace/apps/api/internal/core"
)

func (s *Store) CreateEvalDataset(ctx context.Context, dataset core.EvalDataset) (core.EvalDataset, error) {
	ts := now()
	if dataset.ID == "" {
		dataset.ID = core.NewID()
	}
	dataset.CreatedAt = ts
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return dataset, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `INSERT INTO eval_datasets
		(id, name, created_at, updated_at, created_by, updated_by)
		VALUES (?, ?, ?, ?, 'local', 'local')`,
		dataset.ID, dataset.Name, ts.Format(timeFormat), ts.Format(timeFormat)); err != nil {
		return dataset, err
	}
	for i, c := range dataset.Cases {
		if c.ID == "" {
			c.ID = core.NewID()
		}
		dataset.Cases[i].ID = c.ID
		if _, err := tx.ExecContext(ctx, `INSERT INTO eval_cases
			(id, dataset_id, question, reference_answer, expected_document_ids, expected_chunk_ids, created_at, created_by)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'local')`,
			c.ID, dataset.ID, c.Question, c.ReferenceAnswer, csv(c.ExpectedDocumentIDs), csv(c.ExpectedChunkIDs), ts.Format(timeFormat)); err != nil {
			return dataset, err
		}
	}
	return dataset, tx.Commit()
}

func (s *Store) GetEvalDataset(ctx context.Context, id string) (core.EvalDataset, error) {
	var dataset core.EvalDataset
	var createdAt string
	err := s.db.QueryRowContext(ctx, `SELECT id, name, created_at FROM eval_datasets WHERE id = ?`, id).
		Scan(&dataset.ID, &dataset.Name, &createdAt)
	if err != nil {
		return dataset, normalizeErr(err)
	}
	dataset.CreatedAt = parseTime(createdAt)

	rows, err := s.db.QueryContext(ctx, `SELECT id, question, reference_answer, expected_document_ids, expected_chunk_ids
		FROM eval_cases WHERE dataset_id = ? ORDER BY created_at ASC`, id)
	if err != nil {
		return dataset, err
	}
	defer rows.Close()
	for rows.Next() {
		var c core.EvalCase
		var docIDs, chunkIDs string
		if err := rows.Scan(&c.ID, &c.Question, &c.ReferenceAnswer, &docIDs, &chunkIDs); err != nil {
			return dataset, err
		}
		c.ExpectedDocumentIDs = splitCSV(docIDs)
		c.ExpectedChunkIDs = splitCSV(chunkIDs)
		dataset.Cases = append(dataset.Cases, c)
	}
	return dataset, rows.Err()
}

func (s *Store) SaveEvalRun(ctx context.Context, run core.EvalRun) (core.EvalRun, error) {
	ts := now()
	if run.ID == "" {
		run.ID = core.NewID()
	}
	if run.CreatedAt.IsZero() {
		run.CreatedAt = ts
	}
	metrics, err := json.Marshal(run.Metrics)
	if err != nil {
		return run, err
	}
	cases, err := json.Marshal(run.Cases)
	if err != nil {
		return run, err
	}
	var completed *string
	if run.CompletedAt != nil {
		value := run.CompletedAt.Format(timeFormat)
		completed = &value
	}
	_, err = s.db.ExecContext(ctx, `INSERT OR REPLACE INTO eval_runs
		(id, dataset_id, strategy, top_k, status, metrics_json, cases_json, created_at, completed_at, created_by, updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'local', 'local')`,
		run.ID, run.DatasetID, run.Strategy, run.TopK, run.Status, string(metrics), string(cases), run.CreatedAt.Format(timeFormat), completed)
	return run, err
}

func (s *Store) ListEvalRuns(ctx context.Context) ([]core.EvalRun, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, dataset_id, strategy, top_k, status, metrics_json, '[]', created_at, completed_at
		FROM eval_runs ORDER BY created_at DESC, rowid DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	runs := []core.EvalRun{}
	for rows.Next() {
		run, err := scanEvalRun(rows)
		if err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}

func (s *Store) GetEvalRun(ctx context.Context, id string) (core.EvalRun, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, dataset_id, strategy, top_k, status, metrics_json, cases_json, created_at, completed_at
		FROM eval_runs WHERE id = ?`, id)
	run, err := scanEvalRun(row)
	return run, normalizeErr(err)
}

func scanEvalRun(scanner interface {
	Scan(dest ...any) error
}) (core.EvalRun, error) {
	var run core.EvalRun
	var metricsJSON, casesJSON, createdAt string
	var completedAt *string
	err := scanner.Scan(&run.ID, &run.DatasetID, &run.Strategy, &run.TopK, &run.Status, &metricsJSON, &casesJSON, &createdAt, &completedAt)
	if err != nil {
		return run, err
	}
	run.CreatedAt = parseTime(createdAt)
	if completedAt != nil {
		t := parseTime(*completedAt)
		run.CompletedAt = &t
	}
	if err := json.Unmarshal([]byte(metricsJSON), &run.Metrics); err != nil {
		return run, err
	}
	if run.Metrics == nil {
		run.Metrics = []core.EvalMetric{}
	}
	if err := json.Unmarshal([]byte(casesJSON), &run.Cases); err != nil {
		return run, err
	}
	return run, nil
}
