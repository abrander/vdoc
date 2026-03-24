package vdoc

import (
	"errors"
)

// settings holds the configuration for both the Database and
// Collection. It can only be modified through the provided
// Option functions.
type settings struct {
	searchEmbed      EmbeddingsFunc
	storeEmbed       EmbeddingsFunc
	searchPreprocess func(string) string
	storePreprocess  func(string) string
	splitFunc        SplitFunc
	maxChunkSize     int
}

// EmbeddingsFunc is a function type that takes a string input
// and returns a slice of float32 values representing the
// embeddings, along with an error if the embedding generation
// fails.
type EmbeddingsFunc func(text string) ([]float32, error)

// SplitFunc is a function type that takes a string input and a
// maximum chunk size, and returns a slice of strings representing
// the split chunks of the input text. This can be used to
// customize how documents are divided into smaller pieces for
// embedding generation.
type SplitFunc func(text string, maxChunkSize int) []string

func (s *settings) apply(options []Option) {
	s.splitFunc = splitText

	for _, opt := range options {
		opt(s)
	}
}

func (s *settings) validate() error {
	if s.searchEmbed == nil {
		return errors.New("search embedding function is required")
	}

	if s.storeEmbed == nil {
		return errors.New("store embedding function is required")
	}

	if s.splitFunc == nil {
		return errors.New("split function is required")
	}

	if s.maxChunkSize <= 0 {
		return errors.New("max chunk size must be greater than zero")
	}

	return nil
}

type Option func(*settings)

// WithSearchEmbeddings sets the embedding function for search
// operations.
func WithSearchEmbeddings(f EmbeddingsFunc) Option {
	return func(s *settings) {
		s.searchEmbed = f
	}
}

// WithStoreEmbeddings sets the embedding function for store
// operations.
func WithStoreEmbeddings(f EmbeddingsFunc) Option {
	return func(s *settings) {
		s.storeEmbed = f
	}
}

// WithEmbeddings sets the same embedding function for both
// search and store operations.
func WithEmbeddings(f EmbeddingsFunc) Option {
	return func(s *settings) {
		s.searchEmbed = f
		s.storeEmbed = f
	}
}

// WithSearchPreprocess sets the preprocessing function for
// search operations.
func WithSearchPreprocess(f func(string) string) Option {
	return func(s *settings) {
		s.searchPreprocess = f
	}
}

// WithStorePreprocess sets the preprocessing function for
// store operations.
func WithStorePreprocess(f func(string) string) Option {
	return func(s *settings) {
		s.storePreprocess = f
	}
}

// WithPreprocess sets the same preprocessing function for
// both search and store operations.
func WithPreprocess(f func(string) string) Option {
	return func(s *settings) {
		s.searchPreprocess = f
		s.storePreprocess = f
	}
}

// WithSplitFunc sets the function used to split documents into
// chunks for embedding generation. This allows for customization
// of how documents are divided into smaller pieces, which can be
// important for handling long documents or optimizing embedding
// quality.
// If you for example process code, it might be beneficial to
// split on syntax elements rather than just by character count
// and newlines.
func WithSplitFunc(f SplitFunc) Option {
	return func(s *settings) {
		s.splitFunc = f
	}
}

// WithMaxChunkSize sets the maximum chunk size for document
// processing. This can be used to control how documents are
// split into smaller pieces for embeddings.
func WithMaxChunkSize(size int) Option {
	return func(s *settings) {
		s.maxChunkSize = size
	}
}

// WithNomicEmbedTextV2Model is a convenience option for using
// the Nomic Embed Text V2 model for both search and store
// embeddings. It takes the base URL, API key, and model name
// as parameters and sets up the embedding functions accordingly.
func WithNomicEmbedTextV2Model(baseUrl string, apiKey string, model string) Option {
	const searchPrefix = "search_query: "
	const storePrefix = "search_document: "

	return func(s *settings) {
		s.searchEmbed = NewOpenAICompatibleEmbeddingsFunc(baseUrl, apiKey, model, searchPrefix)
		s.storeEmbed = NewOpenAICompatibleEmbeddingsFunc(baseUrl, apiKey, model, storePrefix)
	}
}
