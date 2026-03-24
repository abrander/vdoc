package vdoc

import (
	"errors"
	"path"
	"testing"
)

func newTestDatabase(t *testing.T) *Database {
	noop := func(s string) string { return s }

	dir := t.TempDir()

	db, err := New(path.Join(dir, "test.db"),
		WithEmbeddings(fakeEmbeddingsFunc),
		WithSearchEmbeddings(fakeEmbeddingsFunc),
		WithStoreEmbeddings(fakeEmbeddingsFunc),
		WithMaxChunkSize(100),
		WithPreprocess(noop),
		WithSearchPreprocess(noop),
		WithStorePreprocess(noop),
		WithSplitFunc(splitText),
	)
	if err != nil {
		t.Fatalf("failed to create database: %v", err)
	}

	t.Cleanup(func() {
		err := db.Close()
		if err != nil {
			t.Errorf("Close() failed: %s", err.Error())
		}
	})

	return db
}

func newCollection(t *testing.T, db *Database, name string) *Collection {
	collection, err := db.Collection(name)
	if err != nil {
		t.Fatalf("failed to create collection: %v", err)
	}

	return collection
}

func TestCollectionCreation(t *testing.T) {
	db := newTestDatabase(t)
	collection := newCollection(t, db, "test")

	if string(collection.name) != "test" {
		t.Errorf("expected collection name 'test', got '%s'", collection.name)
	}
}

func TestCollectionCreationEmptyName(t *testing.T) {
	db := newTestDatabase(t)

	_, err := db.Collection("")
	if err == nil {
		t.Error("expected error when creating collection with empty name")
	}
}

func TestCollectionCreationBadOption(t *testing.T) {
	db := newTestDatabase(t)

	_, err := db.Collection("collection", WithEmbeddings(nil))
	if err == nil {
		t.Error("expected error when creating collection with bad option")
	}
}

func TestCollectionUpsertAndGet(t *testing.T) {
	db := newTestDatabase(t)

	collection := newCollection(t, db, "test")

	doc := Document{
		ID:   "doc1",
		Text: "Hello, world!",
	}

	err := collection.Upsert(doc)
	if err != nil {
		t.Fatalf("failed to upsert document: %v", err)
	}

	retrieved, err := collection.Get("doc1")
	if err != nil {
		t.Fatalf("failed to get document: %v", err)
	}

	if retrieved.ID != "doc1" {
		t.Errorf("expected document ID 'doc1', got '%s'", retrieved.ID)
	}

	if retrieved.Text != "Hello, world!" {
		t.Errorf("expected document text 'Hello, world!', got '%s'", retrieved.Text)
	}
}

func TestCollectionUpsertMultipleDocuments(t *testing.T) {
	db := newTestDatabase(t)
	collection := newCollection(t, db, "test")

	docs := []Document{
		{ID: "doc1", Text: "First document"},
		{ID: "doc2", Text: "Second document"},
		{ID: "doc3", Text: "Third document"},
	}

	err := collection.Upsert(docs...)
	if err != nil {
		t.Fatalf("failed to upsert documents: %v", err)
	}

	for i, expected := range docs {
		retrieved, err := collection.Get(expected.ID)
		if err != nil {
			t.Fatalf("failed to get document %d: %v", i, err)
		}

		if retrieved.ID != expected.ID {
			t.Errorf("expected document ID '%s', got '%s'", expected.ID, retrieved.ID)
		}

		if retrieved.Text != expected.Text {
			t.Errorf("expected document text '%s', got '%s'", expected.Text, retrieved.Text)
		}
	}
}

func TestCollectionUpdateDocument(t *testing.T) {
	db := newTestDatabase(t)
	collection := newCollection(t, db, "test")

	doc := Document{
		ID:   "doc1",
		Text: "Original text",
	}

	err := collection.Upsert(doc)
	if err != nil {
		t.Fatalf("failed to upsert document: %v", err)
	}

	doc.Text = "Updated text"
	err = collection.Upsert(doc)
	if err != nil {
		t.Fatalf("failed to update document: %v", err)
	}

	retrieved, err := collection.Get("doc1")
	if err != nil {
		t.Fatalf("failed to get updated document: %v", err)
	}

	if retrieved.Text != "Updated text" {
		t.Errorf("expected document text 'Updated text', got '%s'", retrieved.Text)
	}
}

func TestCollectionDelete(t *testing.T) {
	db := newTestDatabase(t)
	collection := newCollection(t, db, "test")

	doc := Document{
		ID:   "doc1",
		Text: "Document to delete",
	}

	err := collection.Upsert(doc)
	if err != nil {
		t.Fatalf("failed to upsert document: %v", err)
	}

	err = collection.Delete("doc1")
	if err != nil {
		t.Fatalf("failed to delete document: %v", err)
	}

	_, err = collection.Get("doc1")
	if err != ErrDocumentNotFound {
		t.Errorf("expected ErrDocumentNotFound, got %v", err)
	}
}

func TestCollectionGetNotFound(t *testing.T) {
	db := newTestDatabase(t)
	collection := newCollection(t, db, "test")

	_, err := collection.Get("nonexistent")
	if err != ErrDocumentNotFound {
		t.Errorf("expected ErrDocumentNotFound, got %v", err)
	}
}

func TestCollectionDeleteNonexistent(t *testing.T) {
	db := newTestDatabase(t)
	collection := newCollection(t, db, "test")

	err := collection.Delete("nonexistent")
	if err != nil {
		t.Errorf("unexpected error when deleting nonexistent document: %v", err)
	}
}

func TestCollectionSearch(t *testing.T) {
	db := newTestDatabase(t)
	collection := newCollection(t, db, "test")

	docs := []Document{
		{ID: "doc1", Text: "The quick brown fox"},
		{ID: "doc2", Text: "A fast red fox"},
		{ID: "doc3", Text: "The lazy dog"},
	}

	err := collection.Upsert(docs...)
	if err != nil {
		t.Fatalf("failed to upsert documents: %v", err)
	}

	results, err := collection.Search("fox", 0.0)
	if err != nil {
		t.Fatalf("failed to search: %v", err)
	}

	if len(results) == 0 {
		t.Fatal("expected search results")
	}

	if results[0].Document.ID != "doc1" && results[0].Document.ID != "doc2" {
		t.Errorf("expected first result to be doc1 or doc2, got %s", results[0].Document.ID)
	}
}

func TestCollectionSearchNoResults(t *testing.T) {
	db := newTestDatabase(t)
	collection := newCollection(t, db, "test")

	docs := []Document{
		{ID: "doc1", Text: "The quick brown fox"},
		{ID: "doc2", Text: "A fast red fox"},
	}

	err := collection.Upsert(docs...)
	if err != nil {
		t.Fatalf("failed to upsert documents: %v", err)
	}

	results, err := collection.Search("cat", 0.9)
	if err != nil {
		t.Fatalf("failed to search: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("expected no results, got %d", len(results))
	}
}

func TestCollectionSearchLowSimilarityThreshold(t *testing.T) {
	db := newTestDatabase(t)
	collection := newCollection(t, db, "test")

	docs := []Document{
		{ID: "doc1", Text: "The quick brown fox"},
		{ID: "doc2", Text: "A fast red fox"},
		{ID: "doc3", Text: "The lazy dog"},
	}

	err := collection.Upsert(docs...)
	if err != nil {
		t.Fatalf("failed to upsert documents: %v", err)
	}

	results, err := collection.Search("fox", 0.0)
	if err != nil {
		t.Fatalf("failed to search: %v", err)
	}

	if len(results) < 2 {
		t.Errorf("expected at least 2 results, got %d", len(results))
	}
}

func TestCollectionSearchWithPreprocessing(t *testing.T) {
	db := newTestDatabase(t)
	collection := newCollection(t, db, "test")

	doc := Document{
		ID:   "doc1",
		Text: "Original text",
	}

	err := collection.Upsert(doc)
	if err != nil {
		t.Fatalf("failed to upsert document: %v", err)
	}

	results, err := collection.Search("text", 0.0)
	if err != nil {
		t.Fatalf("failed to search: %v", err)
	}

	if len(results) == 0 {
		t.Fatal("expected search results")
	}
}

func TestCollectionMultipleCollections(t *testing.T) {
	db := newTestDatabase(t)
	collection1 := newCollection(t, db, "collection1")
	collection2 := newCollection(t, db, "collection2")

	doc1 := Document{
		ID:   "doc1",
		Text: "Document in collection 1",
	}

	doc2 := Document{
		ID:   "doc1",
		Text: "Document in collection 2",
	}

	err := collection1.Upsert(doc1)
	if err != nil {
		t.Fatalf("failed to upsert in collection1: %v", err)
	}

	err = collection2.Upsert(doc2)
	if err != nil {
		t.Fatalf("failed to upsert in collection2: %v", err)
	}

	retrieved1, err := collection1.Get("doc1")
	if err != nil {
		t.Fatalf("failed to get from collection1: %v", err)
	}

	retrieved2, err := collection2.Get("doc1")
	if err != nil {
		t.Fatalf("failed to get from collection2: %v", err)
	}

	if retrieved1.Text != "Document in collection 1" {
		t.Errorf("expected 'Document in collection 1', got '%s'", retrieved1.Text)
	}

	if retrieved2.Text != "Document in collection 2" {
		t.Errorf("expected 'Document in collection 2', got '%s'", retrieved2.Text)
	}
}

func TestCollectionSearchWithBoost(t *testing.T) {
	db := newTestDatabase(t)
	collection := newCollection(t, db, "test")

	docs := []Document{
		{ID: "doc1", Text: "The quick brown fox jumps"},
		{ID: "doc2", Text: "A lazy cat sleeps"},
	}

	err := collection.Upsert(docs...)
	if err != nil {
		t.Fatalf("failed to upsert documents: %v", err)
	}

	results, err := collection.Search("fox", 0.0)
	if err != nil {
		t.Fatalf("failed to search: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	if results[0].Document.ID != "doc1" {
		t.Errorf("expected doc1 to have higher similarity (boosted), got %s", results[0].Document.ID)
	}
}

func TestCollectionUpsertEmptyText(t *testing.T) {
	db := newTestDatabase(t)
	collection := newCollection(t, db, "test")

	doc := Document{
		ID:   "doc1",
		Text: "",
	}

	err := collection.Upsert(doc)
	if err != nil {
		t.Fatalf("failed to upsert empty document: %v", err)
	}

	retrieved, err := collection.Get("doc1")
	if err != nil {
		t.Fatalf("failed to get empty document: %v", err)
	}

	if retrieved.Text != "" {
		t.Errorf("expected empty text, got '%s'", retrieved.Text)
	}
}

func TestCollectionValidationOnUpsert(t *testing.T) {
	db := newTestDatabase(t)
	collection := newCollection(t, db, "test")

	doc := Document{
		ID:   "doc1",
		Text: "Test document",
	}

	err := collection.Upsert(doc)
	if err != nil {
		t.Fatalf("unexpected error when upserting: %v", err)
	}

	retrieved, err := collection.Get("doc1")
	if err != nil {
		t.Fatalf("failed to get document: %v", err)
	}

	if retrieved.Text != "Test document" {
		t.Errorf("expected 'Test document', got '%s'", retrieved.Text)
	}
}

func TestCollectionUpsertEmptyID(t *testing.T) {
	db := newTestDatabase(t)
	collection := newCollection(t, db, "test")

	err := collection.Upsert(Document{ID: "", Text: "Test"})
	if err == nil {
		t.Error("expected error when upserting document with empty ID")
	}
}

func TestCollectionFailingEmbeddingsFunction(t *testing.T) {
	db := newTestDatabase(t)
	collection := newCollection(t, db, "test")

	collection.settings.storeEmbed = func(text string) ([]float32, error) {
		return nil, errors.New("embedding function failed")
	}

	err := collection.Upsert(Document{ID: "doc1", Text: "Test"})
	if err == nil {
		t.Error("expected error when embedding function fails")
	}
}

func TestCollectionZeroValue(t *testing.T) {
	var collection Collection

	err := collection.Upsert(Document{ID: "doc1", Text: "Test"})
	if err != ErrNilCollection {
		t.Errorf("expected ErrNilCollection, got %v", err)
	}

	_, err = collection.Get("doc1")
	if err != ErrNilCollection {
		t.Errorf("expected ErrNilCollection, got %v", err)
	}

	_, err = collection.Search("query", 0.3)
	if err != ErrNilCollection {
		t.Errorf("expected ErrNilCollection, got %v", err)
	}

	err = collection.Delete("doc1")
	if err != ErrNilCollection {
		t.Errorf("expected ErrNilCollection, got %v", err)
	}
}

func TestCollectionNil(t *testing.T) {
	var collection *Collection

	err := collection.Upsert(Document{ID: "doc1", Text: "Test"})
	if err != ErrNilCollection {
		t.Errorf("expected ErrNilCollection, got %v", err)
	}

	_, err = collection.Get("doc1")
	if err != ErrNilCollection {
		t.Errorf("expected ErrNilCollection, got %v", err)
	}

	_, err = collection.Search("query", 0.3)
	if err != ErrNilCollection {
		t.Errorf("expected ErrNilCollection, got %v", err)
	}

	err = collection.Delete("doc1")
	if err != ErrNilCollection {
		t.Errorf("expected ErrNilCollection, got %v", err)
	}
}
