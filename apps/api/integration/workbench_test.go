package integration

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Yanis897349/trace/apps/api/internal/config"
	"github.com/Yanis897349/trace/apps/api/internal/httpapi"
	"github.com/Yanis897349/trace/apps/api/internal/provider"
	"github.com/Yanis897349/trace/apps/api/internal/store"
	"github.com/Yanis897349/trace/apps/api/internal/vector"
)

// The browser drives the real API and SQLite store. Only inference and vector
// search are local fixtures. TestQdrantLifecycle exercises the HTTP adapter.
func TestWorkbench(t *testing.T) {
	if os.Getenv("TRACE_TEST_BROWSER") != "1" {
		t.Skip("run pnpm test:e2e from the repository root")
	}
	for _, project := range []string{"desktop", "mobile"} {
		t.Run(project, func(t *testing.T) { testProject(t, project) })
	}
}

func testProject(t *testing.T, project string) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	dir := t.TempDir()
	db, err := store.Open(ctx, "file:"+filepath.Join(dir, "trace.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	server := httptest.NewServer(httpapi.New(httpapi.Dependencies{
		Config: config.Config{DataDir: dir, WebOrigin: "http://127.0.0.1:3100", ChatModel: "answer", EvalModel: "judge"},
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Store:  db,
		Models: browserModel{},
		Vector: vector.NewMemory(),
	}))
	defer server.Close()

	cmd := exec.CommandContext(ctx, "pnpm", "exec", "playwright", "test", "--project="+project)
	cmd.Dir = filepath.Join("..", "..", "web")
	cmd.Env = append(cmd.Environ(), "NEXT_PUBLIC_API_BASE_URL="+server.URL)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}

type browserModel struct{ provider.Fake }

func (browserModel) Chat(_ context.Context, messages []provider.Message, model string) (string, error) {
	if model == "judge" { // Exercise the labeled fallback.
		return `{}`, nil
	}
	prompt := messages[len(messages)-1].Content
	if strings.Contains(prompt, "17 apple trees") && strings.Contains(prompt, "How many trees?") {
		return "17 apple trees [1]", nil
	}
	return "not enough information", nil
}
