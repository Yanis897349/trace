package vector

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEnsureRechecksCollectionAfterConcurrentCreate(t *testing.T) {
	for _, tt := range []struct {
		name, vectors string
		wantErr       bool
	}{
		{"compatible", `{"size":3,"distance":"Cosine"}`, false},
		{"different dimension", `{"size":4,"distance":"Cosine"}`, true},
		{"different metric", `{"size":3,"distance":"Dot"}`, true},
		{"named vectors", `{"named":{"size":3,"distance":"Cosine"}}`, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var methods []string
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/collections/test" {
					t.Errorf("wrong collection path %q", r.URL.Path)
				}
				methods = append(methods, r.Method)
				switch len(methods) {
				case 1:
					w.WriteHeader(http.StatusNotFound)
				case 2:
					w.WriteHeader(http.StatusConflict)
				default:
					fmt.Fprintf(w, `{"result":{"config":{"params":{"vectors":%s}}}}`, tt.vectors)
				}
			}))
			defer s.Close()
			q := NewQdrant(QdrantConfig{URL: s.URL, Collection: "test", Dimension: 3})
			err := q.Ensure(context.Background())
			if (err != nil) != tt.wantErr || strings.Join(methods, " ") != "GET PUT GET" {
				t.Fatalf("requests %v, error %v", methods, err)
			}
		})
	}
}

func TestEnsureDoesNotCreateOnReadFailure(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("unexpected %s after read failure", r.Method)
		}
		w.WriteHeader(http.StatusForbidden)
	}))
	defer s.Close()
	q := NewQdrant(QdrantConfig{URL: s.URL, Collection: "test", Dimension: 3})
	if err := q.Ensure(context.Background()); err == nil {
		t.Fatal("ignored failed collection lookup")
	}
}
