package vdoc

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"go.etcd.io/bbolt"
)

// Collection represents a collection of documents within the
// database. It provides methods for storing, searching,
// retrieving, and deleting documents within the collection.
// Each collection has its own settings for embedding
// generation and preprocessing, which can be customized
// using the provided Option functions. IF no custom settings
// are provided when creating a collection, it will inherit the
// settings from the parent Database.
type Collection struct {
	settings

	name []byte

	db *Database
}

var (
	documentsBucketsName = []byte("documents")
	vectorsBucketsName   = []byte("vectors")
)

// ErrDocumentNotFound is returned when a document with the
// specified ID is not found in the collection. This can happen
// when trying to retrieve a document that does not exist.
var ErrDocumentNotFound = errors.New("document id not found")

// ErrNilCollection is returned when a method is called on a nil or
// uninitialized Collection. This can happen if the Collection was
// not properly created using the Database.Collection() method, or
// if it was set to nil after creation. To avoid this error,
// always ensure that you create a Collection using the
// Database.Collection() method and do not set it to nil. If you
// encounter this error, it indicates a programming mistake where
// a Collection is being used without being properly initialized.
var ErrNilCollection = errors.New("collection is nil or uninitialized")

func (c *Collection) validate() error {
	if c == nil {
		return ErrNilCollection
	}

	if c.db == nil {
		return ErrNilCollection
	}

	return c.settings.validate()
}

// documents returns the BoltDB bucket for storing documents
// in the collection. It assumes that the bucket already exists.
func (c *Collection) documents(tx *bbolt.Tx) *bbolt.Bucket {
	collection := tx.Bucket(c.name)

	return collection.Bucket(documentsBucketsName)
}

// vectors returns the BoltDB bucket for storing vectors in the
// collection. It assumes that the bucket already exists.
func (c *Collection) vectors(tx *bbolt.Tx) *bbolt.Bucket {
	collection := tx.Bucket(c.name)

	return collection.Bucket(vectorsBucketsName)
}

// Collection is the main interface for interacting with a
// specific collection of documents. It provides methods for
// storing, searching, retrieving, and deleting documents
// within the collection.
func (d *Database) Collection(name string, options ...Option) (*Collection, error) {
	err := d.validate()
	if err != nil {
		return nil, err
	}

	if name == "" {
		return nil, errors.New("collection name may not be empty")
	}

	collection := &Collection{
		settings: d.settings,
		db:       d,
		name:     []byte(name),
	}

	collection.settings.apply(options)

	err = collection.validate()
	if err != nil {
		return nil, err
	}

	err = d.bolt.Update(func(tx *bbolt.Tx) error {
		bucket, err := tx.CreateBucketIfNotExists([]byte(collection.name))
		if err != nil {
			return err
		}

		_, err = bucket.CreateBucketIfNotExists(documentsBucketsName)
		if err != nil {
			return err
		}

		_, err = bucket.CreateBucketIfNotExists(vectorsBucketsName)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return collection, nil
}

// Search performs a similarity search on the collection using the
// provided query string. It returns a list of results that have a
// cosine similarity score greater than or equal to the specified
// minimum similarity threshold. The result will be sorted in
// descending order of similarity.
func (c *Collection) Search(query string, minSimilarity float32) ([]Result, error) {
	err := c.validate()
	if err != nil {
		return nil, err
	}

	queryPost := query

	if c.searchPreprocess != nil {
		queryPost = c.searchPreprocess(query)
	}

	vec, err := c.searchEmbed(queryPost)
	if err != nil {
		return nil, err
	}

	normalize(vec)

	var results results

	boost := singleWord(query)

	err = c.db.bolt.View(func(tx *bbolt.Tx) error {
		documents := c.documents(tx)
		vectors := c.vectors(tx)

		return vectors.ForEach(func(id, data []byte) error {
			var vector Vector

			err := vector.unmarshal(data)
			if err != nil {
				return err
			}

			similarity := vector.cosineSimilarity(vec)

			// If the query is a single word, we can boost the similarity
			// score for documents that contain the exact query word. This
			// is a simple heuristic to improve search results for single
			// word queries, which are often more specific and may not be
			// well represented in the vector space. The boost is applied
			// by multiplying the similarity score by a factor (e.g., 2.0)
			// if the document contains the query word, or by a smaller
			// factor (e.g., 0.5) if it does not. This way, documents that
			// contain the exact query word will be ranked higher in the
			// search results, while still allowing other relevant documents
			// to be included based on their vector similarity.
			if boost {
				// This is probably not the most efficient way to check if
				// the document contains the query word, but it is simple
				// and should be fast enough for small to medium
				// collections. For larger collections, we might want to
				// consider a more efficient indexing strategy for exact
				// word matches.
				text, _ := c.get(tx, vector.documentID)

				if similarity > 0 && strings.Contains(text, query) {
					similarity *= 2.0
				} else {
					similarity *= 0.5
				}
			}

			if similarity >= minSimilarity {
				text := documents.Get([]byte(vector.documentID))

				results = append(results, Result{
					Document: &Document{
						ID:   vector.documentID,
						Text: string(text),
					},
					Similarity: similarity,
				})
			}

			return nil
		})
	})
	if err != nil {
		return nil, err
	}

	results.Sort()

	return results, nil
}

// Get retrieves a document from the collection by its ID. If the
// document is not found, it returns an error.
func (c *Collection) Get(id string) (*Document, error) {
	err := c.validate()
	if err != nil {
		return nil, err
	}

	var text string

	err = c.db.bolt.View(func(tx *bbolt.Tx) error {
		var err error

		text, err = c.get(tx, id)

		return err
	})
	if err != nil {
		return nil, err
	}

	doc := &Document{
		ID:   id,
		Text: text,
	}

	return doc, nil
}

func (c *Collection) get(tx *bbolt.Tx, id string) (string, error) {
	data := c.documents(tx).Get([]byte(id))
	if data == nil {
		return "", ErrDocumentNotFound
	}

	return string(data), nil
}

// Upsert inserts or updates one or more documents in the collection.
// If a document with the same ID already exists, it will be updated
// with the new text and vectors. If it does not exist, it will be
// inserted as a new document. The method returns an error if any
// issues occur during the upsert process.
// This will either upsert all documents or none of them, so if an
// error occurs during the upsert of any document, the entire
// operation will be rolled back and no changes will be made to
// the collection.
func (c *Collection) Upsert(documents ...Document) error {
	err := c.validate()
	if err != nil {
		return err
	}

	return c.db.bolt.Update(func(tx *bbolt.Tx) error {
		for _, doc := range documents {
			if err := c.upsert(tx, doc); err != nil {
				return err
			}
		}

		return nil
	})
}

func (c *Collection) upsert(tx *bbolt.Tx, doc Document) error {
	chunks := splitText(doc.Text, c.maxChunkSize)
	documents := c.documents(tx)
	vectors := c.vectors(tx)

	_, err := c.get(tx, doc.ID)
	if err == nil {
		// Document already exists, so we need to delete the old
		// vectors before inserting the new ones.
		err := c.delete(tx, doc.ID)
		if err != nil {
			return err
		}
	}

	for i, chunk := range chunks {
		preprocessed := chunk
		if c.storePreprocess != nil {
			preprocessed = c.storePreprocess(chunk)
		}

		vec, err := c.storeEmbed(preprocessed)
		if err != nil {
			return err
		}

		vector := NewVector(vec, doc.ID)

		key := fmt.Sprintf("%s-%03d\n", doc.ID, i)

		err = vectors.Put([]byte(key), vector.marshal())
		if err != nil {
			return err
		}
	}

	return documents.Put([]byte(doc.ID), []byte(doc.Text))
}

// Delete removes a document from the collection by its ID. It also
// deletes all associated vectors for the document. If the document
// is not found, it returns an error.
func (c *Collection) Delete(id string) error {
	err := c.validate()
	if err != nil {
		return err
	}

	return c.db.bolt.Update(func(tx *bbolt.Tx) error {
		return c.delete(tx, id)
	})
}

func (c *Collection) delete(tx *bbolt.Tx, id string) error {
	err := c.documents(tx).Delete([]byte(id))
	if err != nil {
		return err
	}

	// Delete all vectors associated with the document ID. We can
	// do this efficiently by seeking to the first vector for the
	// document ID and then iterating until we reach a different
	// document ID. The keys are formatted as "documentID-000",
	// "documentID-001", etc., so we can use a prefix search.
	key := fmt.Sprintf("%s-%03d\n", id, 0)
	cursor := c.vectors(tx).Cursor()
	cursor.Seek([]byte(key))

	for k, _ := cursor.Next(); k != nil && bytes.HasPrefix(k, []byte(id+"-")); k, _ = cursor.Next() {
		err := c.vectors(tx).Delete(k)
		if err != nil {
			return err
		}
	}

	return nil
}
