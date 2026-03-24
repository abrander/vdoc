package vdoc

import (
	"testing"
)

func TestSettingsValidateSuccess(t *testing.T) {
	settings := &settings{
		searchEmbed:  fakeEmbeddingsFunc,
		storeEmbed:   fakeEmbeddingsFunc,
		splitFunc:    splitText,
		maxChunkSize: 100,
	}

	err := settings.validate()
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestSettingsValidateMissingSearchEmbed(t *testing.T) {
	settings := &settings{
		storeEmbed:   fakeEmbeddingsFunc,
		splitFunc:    splitText,
		maxChunkSize: 100,
	}

	err := settings.validate()
	if err == nil {
		t.Error("expected error for missing search embedding function")
	}
	if err.Error() != "search embedding function is required" {
		t.Errorf("expected 'search embedding function is required', got %v", err)
	}
}

func TestSettingsValidateMissingStoreEmbed(t *testing.T) {
	settings := &settings{
		searchEmbed:  fakeEmbeddingsFunc,
		splitFunc:    splitText,
		maxChunkSize: 100,
	}

	err := settings.validate()
	if err == nil {
		t.Error("expected error for missing store embedding function")
	}
	if err.Error() != "store embedding function is required" {
		t.Errorf("expected 'store embedding function is required', got %v", err)
	}
}

func TestSettingsValidateMissingSplitFunc(t *testing.T) {
	settings := &settings{
		searchEmbed:  fakeEmbeddingsFunc,
		storeEmbed:   fakeEmbeddingsFunc,
		maxChunkSize: 100,
	}

	err := settings.validate()
	if err == nil {
		t.Error("expected error for missing split function")
	}
	if err.Error() != "split function is required" {
		t.Errorf("expected 'split function is required', got %v", err)
	}
}

func TestSettingsValidateInvalidMaxChunkSize(t *testing.T) {
	settings := &settings{
		searchEmbed:  fakeEmbeddingsFunc,
		storeEmbed:   fakeEmbeddingsFunc,
		splitFunc:    splitText,
		maxChunkSize: 0,
	}

	err := settings.validate()
	if err == nil {
		t.Error("expected error for invalid max chunk size")
	}
	if err.Error() != "max chunk size must be greater than zero" {
		t.Errorf("expected 'max chunk size must be greater than zero', got %v", err)
	}
}

func TestSettingsValidateNegativeMaxChunkSize(t *testing.T) {
	settings := &settings{
		searchEmbed:  fakeEmbeddingsFunc,
		storeEmbed:   fakeEmbeddingsFunc,
		splitFunc:    splitText,
		maxChunkSize: -10,
	}

	err := settings.validate()
	if err == nil {
		t.Error("expected error for negative max chunk size")
	}
}

func TestWithSearchEmbeddings(t *testing.T) {
	settings := &settings{}
	opt := WithSearchEmbeddings(fakeEmbeddingsFunc)
	opt(settings)

	if settings.searchEmbed == nil {
		t.Error("expected searchEmbed to be set")
	}
}

func TestWithStoreEmbeddings(t *testing.T) {
	settings := &settings{}
	opt := WithStoreEmbeddings(fakeEmbeddingsFunc)
	opt(settings)

	if settings.storeEmbed == nil {
		t.Error("expected storeEmbed to be set")
	}
}

func TestWithEmbeddings(t *testing.T) {
	settings := &settings{}
	opt := WithEmbeddings(fakeEmbeddingsFunc)
	opt(settings)

	if settings.searchEmbed == nil {
		t.Error("expected searchEmbed to be set")
	}
	if settings.storeEmbed == nil {
		t.Error("expected storeEmbed to be set")
	}
}

func TestWithSearchPreprocess(t *testing.T) {
	settings := &settings{}
	preprocess := func(s string) string { return s }
	opt := WithSearchPreprocess(preprocess)
	opt(settings)

	if settings.searchPreprocess == nil {
		t.Error("expected searchPreprocess to be set")
	}
}

func TestWithStorePreprocess(t *testing.T) {
	settings := &settings{}
	preprocess := func(s string) string { return s }
	opt := WithStorePreprocess(preprocess)
	opt(settings)

	if settings.storePreprocess == nil {
		t.Error("expected storePreprocess to be set")
	}
}

func TestWithPreprocess(t *testing.T) {
	settings := &settings{}
	preprocess := func(s string) string { return s }
	opt := WithPreprocess(preprocess)
	opt(settings)

	if settings.searchPreprocess == nil {
		t.Error("expected searchPreprocess to be set")
	}
	if settings.storePreprocess == nil {
		t.Error("expected storePreprocess to be set")
	}
}

func TestWithSplitFunc(t *testing.T) {
	settings := &settings{}
	splitFunc := func(text string, maxChunkSize int) []string { return []string{text} }
	opt := WithSplitFunc(splitFunc)
	opt(settings)

	if settings.splitFunc == nil {
		t.Error("expected splitFunc to be set")
	}
}

func TestWithMaxChunkSize(t *testing.T) {
	settings := &settings{}
	opt := WithMaxChunkSize(200)
	opt(settings)

	if settings.maxChunkSize != 200 {
		t.Errorf("expected maxChunkSize to be 200, got %d", settings.maxChunkSize)
	}
}

func TestSettingsApplyWithDefaults(t *testing.T) {
	settings := &settings{}
	options := []Option{
		WithSearchEmbeddings(fakeEmbeddingsFunc),
		WithStoreEmbeddings(fakeEmbeddingsFunc),
		WithMaxChunkSize(100),
	}

	settings.apply(options)

	if settings.splitFunc == nil {
		t.Error("expected splitFunc to be set to default")
	}
}

func TestSettingsApplyWithCustomSplitFunc(t *testing.T) {
	settings := &settings{}
	splitFunc := func(text string, maxChunkSize int) []string { return []string{text} }
	options := []Option{
		WithSearchEmbeddings(fakeEmbeddingsFunc),
		WithStoreEmbeddings(fakeEmbeddingsFunc),
		WithSplitFunc(splitFunc),
		WithMaxChunkSize(100),
	}

	settings.apply(options)

	if settings.splitFunc == nil {
		t.Error("expected splitFunc to be set to custom function")
	}
}
