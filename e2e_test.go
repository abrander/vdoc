package vdoc

import (
	"os"
	"path"
	"testing"
)

const baseURL = "https://hallnet.hallucinators.ai/v1"
const model = "nomic-embed-text-v2-moe.Q8_0"

func TestEmbeddings(t *testing.T) {
	apiKey := os.Getenv("HALLNET_API_KEY")

	if apiKey == "" {
		t.Skip("HALLNET_API_KEY not set")
	}

	embedFunc := NewOpenAICompatibleEmbeddingsFunc(baseURL, apiKey, model, "test: ")

	embedding, err := embedFunc("hello world")
	if err != nil {
		t.Fatalf("embedding failed: %v", err)
	}

	if len(embedding) == 0 {
		t.Fatal("embedding is empty")
	}
}

func TestEnd2End(t *testing.T) {
	apiKey := os.Getenv("HALLNET_API_KEY")

	if apiKey == "" {
		t.Skip("HALLNET_API_KEY not set")
	}

	db, err := New(path.Join(t.TempDir(), "test.db"),
		WithMaxChunkSize(400),
		WithNomicEmbedTextV2Model(baseURL, apiKey, model),
	)
	if err != nil {
		t.Fatalf("failed to create database: %v", err)
	}
	defer db.Close()

	collection, err := db.Collection("test_collection")
	if err != nil {
		t.Fatalf("failed to create collection: %v", err)
	}

	upsert := func(id string, text string) {
		doc := Document{
			ID:   id,
			Text: text,
		}

		err = collection.Upsert(doc)
		if err != nil {
			t.Fatalf("failed to store document: %v", err)
		}
	}

	upsert("doc1", "The computer can contain bits and bytes.")
	upsert("doc2", "The user is a fast running blue fox.")

	search := func(query string) []Result {
		results, err := collection.Search(query, 0.3)
		if err != nil {
			t.Fatalf("failed to search: %v", err)
		}

		return results
	}

	expected := []struct {
		query      string
		expectedID string
	}{
		{"running", "doc2"},
		{"bits", "doc1"},
		{"computer", "doc1"},
		{"fox", "doc2"},
	}

	for _, test := range expected {
		t.Run(test.query, func(t *testing.T) {
			results := search(test.query)

			if len(results) != 1 {
				t.Fatalf("expected 1 result for '%s', got %d", test.query, len(results))
			}

			if results[0].Document.ID != test.expectedID {
				t.Fatalf("expected %s, got %s", test.expectedID, results[0].Document.ID)
			}
		})
	}
}
