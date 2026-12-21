package provider

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestEmbeddingOrderAndShape(t *testing.T) {
	for _, tt := range []struct {
		name, data string
		valid      bool
	}{
		{"reordered", `[{"index":1,"embedding":[3,4]},{"index":0,"embedding":[1,2]}]`, true},
		{"missing", `[{"index":0,"embedding":[1,2]}]`, false},
		{"duplicate", `[{"index":0,"embedding":[1,2]},{"index":0,"embedding":[3,4]}]`, false},
		{"out of range", `[{"index":2,"embedding":[1,2]},{"index":0,"embedding":[3,4]}]`, false},
		{"missing index", `[{"embedding":[1,2]},{"index":1,"embedding":[3,4]}]`, false},
		{"dimension", `[{"index":0,"embedding":[1,2]},{"index":1,"embedding":[3]}]`, false},
		{"empty", `[{"index":0,"embedding":[]},{"index":1,"embedding":[]}]`, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/embeddings" || r.Header.Get("Authorization") != "Bearer test" {
					t.Error("unexpected request")
				}
				fmt.Fprintf(w, `{"data":%s}`, tt.data)
			}))
			defer s.Close()
			c := NewOpenAICompatible(OpenAIConfig{BaseURL: s.URL + "/v1/", APIKey: "test", EmbeddingDim: 2})
			got, err := c.Embeddings(context.Background(), []string{"first", "second"})
			if !tt.valid && err == nil {
				t.Fatalf("accepted invalid vectors %v", got)
			}
			if tt.valid && (err != nil || !reflect.DeepEqual(got, [][]float32{{1, 2}, {3, 4}})) {
				t.Fatalf("got %v, %v", got, err)
			}
		})
	}
}

func TestChatRejectsRedirectsAndEmptyAnswers(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/chat/completions":
			http.Redirect(w, r, "/other", http.StatusTemporaryRedirect)
		case "/empty/chat/completions":
			io.WriteString(w, `{"choices":[{"message":{"content":" "}}]}`)
		default:
			t.Error("followed provider redirect")
		}
	}))
	defer s.Close()
	for _, base := range []string{s.URL, s.URL + "/empty"} {
		c := NewOpenAICompatible(OpenAIConfig{BaseURL: base})
		if _, err := c.Chat(context.Background(), []Message{{Role: "user", Content: "sample"}}, "test"); err == nil {
			t.Error("expected invalid provider response to fail")
		}
	}
}
