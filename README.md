# vdoc

A lightweight vector database for Go, built on BoltDB with OpenAI-compatible
embeddings.

This is highly experimental and subject to change. Use at your own risk. Or
better yet. Don't use it at all. It's not ready for production and may never
be. But if you're curious about how a simple vector database might work in
Go, feel free to explore the code and give feedback.

## Overview

vdoc lets you store documents and search them by semantic similarity. It's
designed to be simple, embeddable, and dependency-light.

## Features

- **Embedded storage** with BoltDB (no external service needed)
- **Semantic search** via cosine similarity on vector embeddings
- **Flexible configuration** via option pattern
- **OpenAI-compatible** embedding APIs (including self-hosted endpoints)
- **Chunking** for documents that exceed embedding limits

## Basic Usage

```go
// Create a database
db, err := vdoc.New("mydb.db",
    vdoc.WithEmbeddings(myEmbeddingFunc),
    vdoc.WithMaxChunkSize(500),
)
if err != nil {
    log.Fatal(err)
}
defer db.Close()

// Create a collection
collection, err := db.Collection("documents")
if err != nil {
    log.Fatal(err)
}

// Store documents
collection.Upsert(vdoc.Document{
    ID:   "doc1",
    Text: "Your content here",
})

// Search
results, err := collection.Search("query", 0.3)
for _, r := range results {
    fmt.Printf("%s: %.2f\n", r.Document.Text, r.Similarity)
}
```

## Embeddings

vdoc doesn't include embeddings directly. Use the provided helpers:

```go
// OpenAI
db, _ := vdoc.New("db.db",
    vdoc.WithEmbeddings(vdoc.NewOpenAIEmbeddings("api-key", "text-embedding-3-small")),
)

// OpenAI-compatible (self-hosted or another provider)
db, _ := vdoc.New("db.db",
    vdoc.WithNomicEmbedTextV2Model("http://localhost:8080/v1", "key", "model"),
)
```

## License

MIT
