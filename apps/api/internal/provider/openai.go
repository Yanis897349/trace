package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type OpenAIConfig struct {
	BaseURL        string
	APIKey         string
	ChatModel      string
	EmbeddingModel string
	HTTPClient     *http.Client
}

type OpenAICompatible struct {
	cfg OpenAIConfig
}

func NewOpenAICompatible(cfg OpenAIConfig) *OpenAICompatible {
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = http.DefaultClient
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	return &OpenAICompatible{cfg: cfg}
}

func (c *OpenAICompatible) Embeddings(ctx context.Context, input []string) ([][]float32, error) {
	body := map[string]any{"model": c.cfg.EmbeddingModel, "input": input}
	var response struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := c.do(ctx, "/embeddings", body, &response); err != nil {
		return nil, err
	}
	out := make([][]float32, 0, len(response.Data))
	for _, item := range response.Data {
		out = append(out, item.Embedding)
	}
	if len(out) != len(input) {
		return nil, fmt.Errorf("embedding provider returned %d vectors for %d inputs", len(out), len(input))
	}
	return out, nil
}

func (c *OpenAICompatible) Chat(ctx context.Context, messages []Message, model string) (string, error) {
	if model == "" {
		model = c.cfg.ChatModel
	}
	body := map[string]any{
		"model":       model,
		"messages":    messages,
		"temperature": 0.1,
	}
	var response struct {
		Choices []struct {
			Message Message `json:"message"`
		} `json:"choices"`
	}
	if err := c.do(ctx, "/chat/completions", body, &response); err != nil {
		return "", err
	}
	if len(response.Choices) == 0 {
		return "", fmt.Errorf("chat provider returned no choices")
	}
	return strings.TrimSpace(response.Choices[0].Message.Content), nil
}

func (c *OpenAICompatible) do(ctx context.Context, path string, body any, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+path, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	}
	res, err := c.cfg.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("provider %s returned %s", path, res.Status)
	}
	return json.NewDecoder(res.Body).Decode(out)
}
