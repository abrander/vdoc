package vdoc

import (
	"errors"
	"io"
	"time"

	"go.etcd.io/bbolt"
)

// Database is the main entry point for interacting with
// the document storage system.
type Database struct {
	settings

	bolt *bbolt.DB
}

var _ io.Closer = (*Database)(nil)

// ErrNilDatabase is returned when a method is called on a nil or
// uninitialized Database. This can happen if the Database was
// not properly created using the New() function, or if it was
// set to nil after creation. To avoid this error, always ensure
// that you create a Database using the New() function and do not
// set it to nil. If you encounter this error, it indicates a
// programming mistake where a Database is being used without
// being properly initialized.
var ErrNilDatabase = errors.New("database is nil or uninitialized")

func (d *Database) validate() error {
	if d == nil {
		return ErrNilDatabase
	}

	if d.bolt == nil {
		return ErrNilDatabase
	}

	return d.settings.validate()
}

func New(path string, options ...Option) (*Database, error) {
	boltOptions := &bbolt.Options{
		Timeout: time.Second,
	}

	b, err := bbolt.Open(path, 0o640, boltOptions)
	if err != nil {
		return nil, err
	}

	d := &Database{
		bolt: b,
	}

	d.settings.apply(options)

	err = d.settings.validate()
	if err != nil {
		return nil, err
	}

	return d, nil
}

func (d *Database) Close() error {
	if d == nil || d.bolt == nil {
		return ErrNilDatabase
	}

	return d.bolt.Close()
}
