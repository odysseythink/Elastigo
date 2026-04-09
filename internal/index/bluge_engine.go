package index

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/blugelabs/bluge"
	"github.com/blugelabs/bluge/search"
	"github.com/odysseythink/Elastigo/internal/document"
	"github.com/odysseythink/Elastigo/internal/mapping"
	"github.com/odysseythink/Elastigo/internal/translog"
)

// BlugeEngine implements Engine using the Bluge search library.
type BlugeEngine struct {
	mu      sync.RWMutex
	writer  *bluge.Writer
	mapping *mapping.IndexMapping
	tlog    *translog.Translog
}

// NewBlugeEngine creates a new BlugeEngine. If path is empty, an in-memory
// index is used. If translogPath is non-empty, a translog is opened and entries are replayed.
func NewBlugeEngine(path string, m *mapping.IndexMapping, translogPath string) (*BlugeEngine, error) {
	var cfg bluge.Config
	if path == "" {
		cfg = bluge.InMemoryOnlyConfig()
	} else {
		cfg = bluge.DefaultConfig(path)
	}

	writer, err := bluge.OpenWriter(cfg)
	if err != nil {
		return nil, fmt.Errorf("bluge open writer: %w", err)
	}

	engine := &BlugeEngine{
		writer:  writer,
		mapping: m,
		tlog:    nil,
	}

	// Open translog if path is provided.
	if translogPath != "" {
		// Create parent directory if needed.
		if err := os.MkdirAll(filepath.Dir(translogPath), 0755); err != nil {
			_ = writer.Close()
			return nil, fmt.Errorf("create translog parent directory: %w", err)
		}

		tlog, err := translog.Open(translogPath)
		if err != nil {
			_ = writer.Close()
			return nil, fmt.Errorf("open translog: %w", err)
		}

		engine.tlog = tlog

		// Replay translog entries.
		if err := engine.replayTranslog(); err != nil {
			_ = tlog.Close()
			_ = writer.Close()
			return nil, fmt.Errorf("replay translog: %w", err)
		}
	}

	return engine, nil
}

// replayTranslog replays all entries from the translog into the index.
func (e *BlugeEngine) replayTranslog() error {
	if e.tlog == nil {
		return nil
	}

	entries, err := e.tlog.ReadAll()
	if err != nil {
		return fmt.Errorf("read translog: %w", err)
	}

	for _, entry := range entries {
		switch entry.Op {
		case translog.OpIndex:
			// Unmarshal source and create bluge doc.
			var source map[string]interface{}
			if len(entry.Source) > 0 {
				if err := json.Unmarshal(entry.Source, &source); err != nil {
					return fmt.Errorf("unmarshal source for doc %s: %w", entry.DocID, err)
				}
			}

			doc := &document.Document{
				ID:     entry.DocID,
				Source: source,
			}

			blugeDoc := bluge.NewDocument(entry.DocID)
			fields := doc.ToBlugeFields(e.mapping)
			for _, f := range fields {
				addBlugeField(blugeDoc, f)
			}

			sourceJSON, err := doc.SourceJSON()
			if err != nil {
				return fmt.Errorf("marshal source for doc %s: %w", entry.DocID, err)
			}
			blugeDoc.AddField(bluge.NewStoredOnlyField("_source", sourceJSON))

			if err := e.writer.Update(blugeDoc.ID(), blugeDoc); err != nil {
				return fmt.Errorf("update bluge doc %s: %w", entry.DocID, err)
			}

		case translog.OpDelete:
			if err := e.writer.Delete(bluge.Identifier(entry.DocID)); err != nil {
				return fmt.Errorf("delete bluge doc %s: %w", entry.DocID, err)
			}

		case translog.OpUpdate:
			// Unmarshal source and create bluge doc.
			var source map[string]interface{}
			if len(entry.Source) > 0 {
				if err := json.Unmarshal(entry.Source, &source); err != nil {
					return fmt.Errorf("unmarshal source for doc %s: %w", entry.DocID, err)
				}
			}

			doc := &document.Document{
				ID:     entry.DocID,
				Source: source,
			}

			blugeDoc := bluge.NewDocument(entry.DocID)
			fields := doc.ToBlugeFields(e.mapping)
			for _, f := range fields {
				addBlugeField(blugeDoc, f)
			}

			sourceJSON, err := doc.SourceJSON()
			if err != nil {
				return fmt.Errorf("marshal source for doc %s: %w", entry.DocID, err)
			}
			blugeDoc.AddField(bluge.NewStoredOnlyField("_source", sourceJSON))

			if err := e.writer.Update(blugeDoc.ID(), blugeDoc); err != nil {
				return fmt.Errorf("update bluge doc %s: %w", entry.DocID, err)
			}
		}
	}

	return nil
}

// Mapping returns the IndexMapping associated with this engine.
func (e *BlugeEngine) Mapping() *mapping.IndexMapping {
	return e.mapping
}

// Reader returns a Bluge Reader for searching. The caller is responsible for
// closing the reader after use.
func (e *BlugeEngine) Reader() (*bluge.Reader, error) {
	return e.writer.Reader()
}

// Index stores or updates a document in the index.
func (e *BlugeEngine) Index(doc *document.Document) (*IndexResult, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Determine if this is a create or update.
	result := "created"
	existing, err := e.getNoLock(doc.ID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		result = "updated"
	}

	// Append to translog before updating bluge.
	if e.tlog != nil {
		sourceJSON, err := doc.SourceJSON()
		if err != nil {
			return nil, fmt.Errorf("marshal source: %w", err)
		}

		entry := translog.Entry{
			Op:     translog.OpIndex,
			DocID:  doc.ID,
			Source: sourceJSON,
		}

		if err := e.tlog.Append(entry); err != nil {
			return nil, fmt.Errorf("append to translog: %w", err)
		}

		if err := e.tlog.Sync(); err != nil {
			return nil, fmt.Errorf("sync translog: %w", err)
		}
	}

	blugeDoc := bluge.NewDocument(doc.ID)

	// Add mapped fields.
	fields := doc.ToBlugeFields(e.mapping)
	for _, f := range fields {
		addBlugeField(blugeDoc, f)
	}

	// Store the _source as JSON.
	sourceJSON, err := doc.SourceJSON()
	if err != nil {
		return nil, fmt.Errorf("marshal source: %w", err)
	}
	blugeDoc.AddField(bluge.NewStoredOnlyField("_source", sourceJSON))

	if err := e.writer.Update(blugeDoc.ID(), blugeDoc); err != nil {
		return nil, fmt.Errorf("bluge update: %w", err)
	}

	return &IndexResult{
		ID:      doc.ID,
		Version: doc.Version,
		Result:  result,
	}, nil
}

// Get retrieves a document by ID. Returns nil (not an error) when not found.
func (e *BlugeEngine) Get(id string) (*document.Document, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.getNoLock(id)
}

// getNoLock is the internal, non-locking version of Get.
func (e *BlugeEngine) getNoLock(id string) (*document.Document, error) {
	reader, err := e.writer.Reader()
	if err != nil {
		return nil, fmt.Errorf("bluge reader: %w", err)
	}
	defer reader.Close()

	query := bluge.NewTermQuery(id).SetField("_id")
	req := bluge.NewTopNSearch(1, query)

	iter, err := reader.Search(context.Background(), req)
	if err != nil {
		return nil, fmt.Errorf("bluge search: %w", err)
	}

	match, err := iter.Next()
	if err != nil {
		return nil, fmt.Errorf("bluge next: %w", err)
	}
	if match == nil {
		return nil, nil
	}

	return docFromMatch(reader, match, id)
}

// Delete removes a document by ID. Returns Found=false if the document does
// not exist.
func (e *BlugeEngine) Delete(id string) (*DeleteResult, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	existing, err := e.getNoLock(id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return &DeleteResult{ID: id, Found: false}, nil
	}

	// Append to translog before deleting from bluge.
	if e.tlog != nil {
		entry := translog.Entry{
			Op:    translog.OpDelete,
			DocID: id,
		}

		if err := e.tlog.Append(entry); err != nil {
			return nil, fmt.Errorf("append to translog: %w", err)
		}

		if err := e.tlog.Sync(); err != nil {
			return nil, fmt.Errorf("sync translog: %w", err)
		}
	}

	if err := e.writer.Delete(bluge.Identifier(id)); err != nil {
		return nil, fmt.Errorf("bluge delete: %w", err)
	}

	return &DeleteResult{ID: id, Found: true}, nil
}

// DocCount returns the total number of documents in the index.
func (e *BlugeEngine) DocCount() (uint64, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	reader, err := e.writer.Reader()
	if err != nil {
		return 0, fmt.Errorf("bluge reader: %w", err)
	}
	defer reader.Close()

	req := bluge.NewTopNSearch(0, bluge.NewMatchAllQuery()).WithStandardAggregations()
	iter, err := reader.Search(context.Background(), req)
	if err != nil {
		return 0, fmt.Errorf("bluge search: %w", err)
	}

	// Drain the iterator so aggregations are fully computed.
	for {
		match, err := iter.Next()
		if err != nil {
			return 0, fmt.Errorf("bluge next: %w", err)
		}
		if match == nil {
			break
		}
	}

	return iter.Aggregations().Count(), nil
}

// Update applies a partial source update to an existing document.
// The partialSource fields are merged (key-level) into the existing document source.
// Returns an error if the document does not exist.
func (e *BlugeEngine) Update(id string, partialSource map[string]interface{}) (*IndexResult, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	existing, err := e.getNoLock(id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, fmt.Errorf("document [%s] not found", id)
	}

	// Merge partialSource into existing source (key-level merge).
	merged := existing.Source
	if merged == nil {
		merged = make(map[string]interface{})
	}
	for k, v := range partialSource {
		merged[k] = v
	}

	// Re-index the merged document using the same indexing logic.
	doc := &document.Document{
		ID:     id,
		Source: merged,
	}

	// Append to translog before updating bluge.
	if e.tlog != nil {
		mergedJSON, err := doc.SourceJSON()
		if err != nil {
			return nil, fmt.Errorf("marshal source: %w", err)
		}

		entry := translog.Entry{
			Op:     translog.OpUpdate,
			DocID:  id,
			Source: mergedJSON,
		}

		if err := e.tlog.Append(entry); err != nil {
			return nil, fmt.Errorf("append to translog: %w", err)
		}

		if err := e.tlog.Sync(); err != nil {
			return nil, fmt.Errorf("sync translog: %w", err)
		}
	}

	blugeDoc := bluge.NewDocument(id)
	fields := doc.ToBlugeFields(e.mapping)
	for _, f := range fields {
		addBlugeField(blugeDoc, f)
	}

	sourceJSON, err := doc.SourceJSON()
	if err != nil {
		return nil, fmt.Errorf("marshal source: %w", err)
	}
	blugeDoc.AddField(bluge.NewStoredOnlyField("_source", sourceJSON))

	if err := e.writer.Update(blugeDoc.ID(), blugeDoc); err != nil {
		return nil, fmt.Errorf("bluge update: %w", err)
	}

	return &IndexResult{
		ID:      id,
		Version: existing.Version + 1,
		Result:  "updated",
	}, nil
}

// Commit checkpoints the translog (truncates it after flushing to disk).
func (e *BlugeEngine) Commit() error {
	if e.tlog != nil {
		return e.tlog.Checkpoint()
	}
	return nil
}

// Close shuts down the underlying Bluge writer and closes the translog.
func (e *BlugeEngine) Close() error {
	var firstErr error

	if e.tlog != nil {
		if err := e.tlog.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}

	if err := e.writer.Close(); err != nil && firstErr == nil {
		firstErr = err
	}

	return firstErr
}

// addBlugeField converts a document.BlugeField into one or more Bluge fields
// and adds them to the document.
// AllDocs returns every document stored in this shard as a slice of raw maps.
// Each entry has "_id" (string) and "_source" (map[string]interface{}).
func (e *BlugeEngine) AllDocs() ([]map[string]interface{}, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	reader, err := e.writer.Reader()
	if err != nil {
		return nil, fmt.Errorf("bluge reader: %w", err)
	}
	defer reader.Close()

	// Use a large TopN to return all documents.
	req := bluge.NewTopNSearch(1_000_000, bluge.NewMatchAllQuery())
	iter, err := reader.Search(context.Background(), req)
	if err != nil {
		return nil, fmt.Errorf("bluge search: %w", err)
	}

	var results []map[string]interface{}
	for {
		match, err := iter.Next()
		if err != nil {
			return nil, fmt.Errorf("bluge next: %w", err)
		}
		if match == nil {
			break
		}

		var id string
		var sourceBytes []byte
		if err := reader.VisitStoredFields(match.Number, func(field string, value []byte) bool {
			switch field {
			case "_id":
				id = string(value)
			case "_source":
				sourceBytes = make([]byte, len(value))
				copy(sourceBytes, value)
			}
			return true
		}); err != nil {
			return nil, fmt.Errorf("visit stored fields: %w", err)
		}

		if sourceBytes == nil {
			continue
		}
		var src map[string]interface{}
		if err := json.Unmarshal(sourceBytes, &src); err != nil {
			continue
		}
		results = append(results, map[string]interface{}{
			"_id":     id,
			"_source": src,
		})
	}
	return results, nil
}

func addBlugeField(blugeDoc *bluge.Document, f document.BlugeField) {
	name := f.Name
	value := f.Value

	switch f.Type {
	case mapping.FieldTypeText:
		str := document.ValueToString(f.Type, value)
		blugeDoc.AddField(bluge.NewTextField(name, str).SearchTermPositions().StoreValue())

	case mapping.FieldTypeKeyword:
		str := document.ValueToString(f.Type, value)
		blugeDoc.AddField(bluge.NewKeywordField(name, str).StoreValue())

	case mapping.FieldTypeLong, mapping.FieldTypeInteger, mapping.FieldTypeShort, mapping.FieldTypeByte:
		var num float64
		switch v := value.(type) {
		case float64:
			num = v
		case int64:
			num = float64(v)
		case int:
			num = float64(v)
		}
		blugeDoc.AddField(bluge.NewNumericField(name, num).StoreValue())

	case mapping.FieldTypeDouble, mapping.FieldTypeFloat, mapping.FieldTypeHalfFloat:
		var num float64
		if v, ok := value.(float64); ok {
			num = v
		}
		blugeDoc.AddField(bluge.NewNumericField(name, num).StoreValue())

	case mapping.FieldTypeBoolean:
		boolStr := "false"
		switch v := value.(type) {
		case bool:
			if v {
				boolStr = "true"
			}
		case string:
			boolStr = v
		}
		blugeDoc.AddField(bluge.NewKeywordField(name, boolStr).StoreValue())

	case mapping.FieldTypeDate:
		dateStr := document.ValueToString(f.Type, value)
		blugeDoc.AddField(bluge.NewKeywordField(name, dateStr).StoreValue())

	case mapping.FieldTypeDenseVector, mapping.FieldTypeSparseVector:
		// Store vectors as JSON; they are not indexed in Bluge (searched via VectorIndex).
		var jsonBytes []byte
		switch v := value.(type) {
		case []byte:
			jsonBytes = v
		default:
			if b, err := json.Marshal(value); err == nil {
				jsonBytes = b
			}
		}
		if jsonBytes != nil {
			blugeDoc.AddField(bluge.NewStoredOnlyField(name, jsonBytes))
		}

	default:
		str := document.ValueToString(f.Type, value)
		blugeDoc.AddField(bluge.NewTextField(name, str).StoreValue())
	}
}

// docFromMatch extracts a Document from a Bluge DocumentMatch by reading the
// stored _source field via the reader.
func docFromMatch(reader *bluge.Reader, match *search.DocumentMatch, id string) (*document.Document, error) {
	var sourceBytes []byte

	err := reader.VisitStoredFields(match.Number, func(field string, value []byte) bool {
		if field == "_source" {
			sourceBytes = make([]byte, len(value))
			copy(sourceBytes, value)
		}
		return true
	})
	if err != nil {
		return nil, fmt.Errorf("visit stored fields: %w", err)
	}

	if sourceBytes == nil {
		return nil, nil
	}

	var source map[string]interface{}
	if err := json.Unmarshal(sourceBytes, &source); err != nil {
		return nil, fmt.Errorf("unmarshal source: %w", err)
	}

	return &document.Document{
		ID:      id,
		Source:  source,
		Version: 1,
	}, nil
}
