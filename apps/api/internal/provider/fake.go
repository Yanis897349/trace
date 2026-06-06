package provider

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"strings"
)

type Fake struct {
	Dimension int
}

func (f Fake) Embeddings(_ context.Context, input []string) ([][]float32, error) {
	dim := f.Dimension
	if dim == 0 {
		dim = 32
	}
	out := make([][]float32, 0, len(input))
	for _, text := range input {
		vec := make([]float32, dim)
		words := strings.Fields(strings.ToLower(text))
		if len(words) == 0 {
			words = []string{text}
		}
		for _, word := range words {
			sum := sha256.Sum256([]byte(word))
			idx := int(binary.BigEndian.Uint32(sum[:4]) % uint32(dim))
			vec[idx] += 1
		}
		out = append(out, vec)
	}
	return out, nil
}

func (f Fake) Chat(_ context.Context, messages []Message, _ string) (string, error) {
	if len(messages) == 0 {
		return "not enough information", nil
	}
	last := messages[len(messages)-1].Content
	if strings.Contains(strings.ToLower(last), "capital") {
		return "The answer is supported by the provided context. [chunk]", nil
	}
	return "not enough information", nil
}
