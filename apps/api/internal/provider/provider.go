package provider

import "context"

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Client interface {
	Embeddings(ctx context.Context, input []string) ([][]float32, error)
	Chat(ctx context.Context, messages []Message, model string) (string, error)
}
