package index

import "github.com/odysseythink/Elastigo/internal/document"

type IndexResult struct {
	ID      string
	Version int64
	Result  string // "created" or "updated"
}

type DeleteResult struct {
	ID    string
	Found bool
}

type Engine interface {
	Index(doc *document.Document) (*IndexResult, error)
	Get(id string) (*document.Document, error)
	Delete(id string) (*DeleteResult, error)
	DocCount() (uint64, error)
	Close() error
}
