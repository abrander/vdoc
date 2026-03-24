package vdoc

import (
	"path"
	"testing"
)

func fakeEmbeddingsFunc(text string) ([]float32, error) {
	return []float32{1.0, 2.0, 3.0}, nil
}

func TestDatabaseNewClose(t *testing.T) {
	dir := t.TempDir()

	db, err := New(path.Join(dir, "test.db"),
		WithEmbeddings(fakeEmbeddingsFunc),
		WithMaxChunkSize(100),
	)
	if err != nil {
		t.Fatalf("failed to create database: %v", err)
	}

	if db == nil {
		t.Fatal("expected non-nil database")
	}

	err = db.Close()
	if err != nil {
		t.Fatalf("failed to close database: %v", err)
	}
}

func TestDatabaseDir(t *testing.T) {
	dir := t.TempDir()

	db, err := New(dir,
		WithEmbeddings(fakeEmbeddingsFunc),
		WithMaxChunkSize(100),
	)
	if err == nil {
		t.Errorf("expected error when creating database with directory path")
	}

	if db != nil {
		t.Errorf("expected nil database")
	}
}

func TestDatbaseValidateError(t *testing.T) {
	dir := t.TempDir()

	db, err := New(path.Join(dir, "test.db"),
		WithEmbeddings(fakeEmbeddingsFunc),
		WithMaxChunkSize(0), // Invalid max chunk size
	)
	if err == nil {
		t.Errorf("expected error when creating database with invalid max chunk size")
	}

	if db != nil {
		t.Errorf("expected nil database")
	}
}

func TestDatabaseZeroValue(t *testing.T) {
	var database Database

	_, err := database.Collection("collection")
	if err != ErrNilDatabase {
		t.Errorf("expected ErrNilDatabase on Collection(), got %v", err)
	}

	err = database.Close()
	if err != ErrNilDatabase {
		t.Errorf("expected ErrNilDatabase on Close(), got %v", err)
	}
}

func TestDatabaseNil(t *testing.T) {
	var database *Database

	_, err := database.Collection("collection")
	if err != ErrNilDatabase {
		t.Errorf("expected ErrNilDatabase on Collection(), got %v", err)
	}

	err = database.Close()
	if err != ErrNilDatabase {
		t.Errorf("expected ErrNilDatabase on Close(), got %v", err)
	}
}
