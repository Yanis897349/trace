package config

import (
	"strings"
	"testing"
)

func TestLocalDefaultsAndOverrides(t *testing.T) {
	for _, key := range []string{"TRACE_HTTP_ADDR", "TRACE_WEB_ORIGIN", "TRACE_DATABASE_URL", "TRACE_QDRANT_COLLECTION", "TRACE_EMBEDDING_DIM"} {
		t.Setenv(key, "")
	}
	t.Setenv("TRACE_DATA_DIR", "somewhere")
	cfg, err := Load()
	if err != nil || cfg.HTTPAddr != "127.0.0.1:8080" || !strings.Contains(cfg.DatabaseURL, "somewhere") {
		t.Fatalf("defaults: %+v %v", cfg.HTTPAddr, err)
	}
	t.Setenv("TRACE_HTTP_ADDR", ":8811")
	cfg, err = Load()
	if err != nil || cfg.HTTPAddr != "127.0.0.1:8811" {
		t.Fatalf("legacy address: %q, %v", cfg.HTTPAddr, err)
	}
	for key, value := range map[string]string{"TRACE_WEB_ORIGIN": "*", "TRACE_QDRANT_COLLECTION": "../another", "TRACE_EMBEDDING_DIM": "-1"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, value)
			if _, err := Load(); err == nil {
				t.Errorf("accepted %s=%q", key, value)
			}
		})
	}
}
