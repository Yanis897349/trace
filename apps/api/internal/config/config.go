package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	WebOrigin        string
	HTTPAddr         string
	DataDir          string
	DatabaseURL      string
	QdrantURL        string
	QdrantCollection string
	LLMBaseURL       string
	LLMAPIKey        string
	ChatModel        string
	EmbeddingModel   string
	EmbeddingDim     int
	EvalModel        string
}

func Load() (Config, error) {
	embeddingDim, err := strconv.Atoi(env("TRACE_EMBEDDING_DIM", "768"))
	if err != nil || embeddingDim <= 0 {
		return Config{}, fmt.Errorf("TRACE_EMBEDDING_DIM must be a positive integer")
	}

	origin := os.Getenv("TRACE_WEB_ORIGIN")
	if origin != "" {
		u, err := url.Parse(origin)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || origin != u.Scheme+"://"+u.Host {
			return Config{}, fmt.Errorf("TRACE_WEB_ORIGIN must be an HTTP origin without a path")
		}
	}
	collection := env("TRACE_QDRANT_COLLECTION", "trace_chunks")
	if collection == "." || collection == ".." || strings.ContainsAny(collection, "/?#") {
		return Config{}, fmt.Errorf("TRACE_QDRANT_COLLECTION must name one collection")
	}
	addr := env("TRACE_HTTP_ADDR", "127.0.0.1:8080")
	// Older example files set only a port. Keep them on loopback.
	if strings.HasPrefix(addr, ":") {
		addr = "127.0.0.1" + addr
	}
	dataDir := env("TRACE_DATA_DIR", "./data")
	return Config{
		WebOrigin:        origin,
		HTTPAddr:         addr,
		DataDir:          dataDir,
		DatabaseURL:      env("TRACE_DATABASE_URL", "file:"+filepath.Join(dataDir, "trace.db")+"?_pragma=foreign_keys(1)"),
		QdrantURL:        env("TRACE_QDRANT_URL", "http://127.0.0.1:6333"),
		QdrantCollection: collection,
		LLMBaseURL:       env("TRACE_LLM_BASE_URL", "http://127.0.0.1:11434/v1"),
		LLMAPIKey:        env("TRACE_LLM_API_KEY", "ollama"),
		ChatModel:        env("TRACE_CHAT_MODEL", "llama3.1:8b"),
		EmbeddingModel:   env("TRACE_EMBEDDING_MODEL", "nomic-embed-text"),
		EmbeddingDim:     embeddingDim,
		EvalModel:        env("TRACE_EVAL_MODEL", env("TRACE_CHAT_MODEL", "llama3.1:8b")),
	}, nil
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
