package config

import (
	"os"
	"strconv"
)

type Config struct {
	Env              string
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

func Load() Config {
	embeddingDim, err := strconv.Atoi(env("TRACE_EMBEDDING_DIM", "768"))
	if err != nil || embeddingDim <= 0 {
		embeddingDim = 768
	}

	return Config{
		Env:              env("TRACE_ENV", "development"),
		HTTPAddr:         env("TRACE_HTTP_ADDR", ":8080"),
		DataDir:          env("TRACE_DATA_DIR", "./data"),
		DatabaseURL:      env("TRACE_DATABASE_URL", "file:./data/trace.db?_pragma=foreign_keys(1)"),
		QdrantURL:        env("TRACE_QDRANT_URL", "http://localhost:6333"),
		QdrantCollection: env("TRACE_QDRANT_COLLECTION", "trace_chunks"),
		LLMBaseURL:       env("TRACE_LLM_BASE_URL", "http://localhost:11434/v1"),
		LLMAPIKey:        env("TRACE_LLM_API_KEY", "ollama"),
		ChatModel:        env("TRACE_CHAT_MODEL", "llama3.1:8b"),
		EmbeddingModel:   env("TRACE_EMBEDDING_MODEL", "nomic-embed-text"),
		EmbeddingDim:     embeddingDim,
		EvalModel:        env("TRACE_EVAL_MODEL", env("TRACE_CHAT_MODEL", "llama3.1:8b")),
	}
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
