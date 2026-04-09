package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/blugelabs/bluge"
	bluge_search "github.com/blugelabs/bluge/search"
	"github.com/odysseythink/Elastigo/internal/document"
	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterReindexAPI registers the _reindex endpoint.
func RegisterReindexAPI(router *server.Router, indices *index.IndicesService) {
	router.HandleFunc(http.MethodPost, "/_reindex", handleReindex(indices))
}

// extractDocFromMatch extracts a *document.Document from a Bluge DocumentMatch
// by visiting the stored _source and _id fields via the reader.
func extractDocFromMatch(reader *bluge.Reader, match *bluge_search.DocumentMatch) (*document.Document, error) {
	var sourceBytes []byte
	var docID string

	err := reader.VisitStoredFields(match.Number, func(field string, value []byte) bool {
		switch field {
		case "_source":
			sourceBytes = make([]byte, len(value))
			copy(sourceBytes, value)
		case "_id":
			docID = string(value)
		}
		return true
	})
	if err != nil {
		return nil, err
	}

	if sourceBytes == nil {
		return nil, nil
	}

	var source map[string]interface{}
	if err := json.Unmarshal(sourceBytes, &source); err != nil {
		return nil, err
	}

	return &document.Document{
		ID:      docID,
		Source:  source,
		Version: 1,
	}, nil
}

// handleReindex handles POST /_reindex.
// Body: {"source": {"index": "src"}, "dest": {"index": "dst"}}
func handleReindex(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		var body struct {
			Source struct {
				Index string `json:"index"`
			} `json:"source"`
			Dest struct {
				Index string `json:"index"`
			} `json:"dest"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", err.Error())
			return
		}

		srcName := body.Source.Index
		dstName := body.Dest.Index

		if srcName == "" || dstName == "" {
			WriteError(w, http.StatusBadRequest, "parse_exception", "source.index and dest.index are required")
			return
		}

		srcSI, ok := indices.Get(srcName)
		if !ok {
			WriteError(w, http.StatusNotFound, "index_not_found_exception", "no such index ["+srcName+"]")
			return
		}
		dstSI, ok := indices.Get(dstName)
		if !ok {
			// Auto-create the destination index if it doesn't exist.
			if err := indices.Create(dstName, nil); err != nil {
				WriteError(w, http.StatusInternalServerError, "index_creation_exception", err.Error())
				return
			}
			dstSI, ok = indices.Get(dstName)
			if !ok {
				WriteError(w, http.StatusInternalServerError, "index_creation_exception", "failed to retrieve newly created index ["+dstName+"]")
				return
			}
		}

		var created int
		var total int
		for _, shard := range srcSI.Shards() {
			reader, err := shard.Reader()
			if err != nil {
				WriteError(w, http.StatusInternalServerError, "search_phase_execution_exception", err.Error())
				return
			}

			req := bluge.NewTopNSearch(10_000_000, bluge.NewMatchAllQuery()).WithStandardAggregations()
			iter, err := reader.Search(context.Background(), req)
			if err != nil {
				reader.Close()
				WriteError(w, http.StatusInternalServerError, "search_phase_execution_exception", err.Error())
				return
			}

			shardErr := false
			for {
				match, err := iter.Next()
				if err != nil {
					reader.Close()
					WriteError(w, http.StatusInternalServerError, "search_phase_execution_exception", err.Error())
					shardErr = true
					break
				}
				if match == nil {
					break
				}
				total++

				doc, err := extractDocFromMatch(reader, match)
				if err != nil || doc == nil {
					continue
				}

				if _, err := dstSI.Index(doc); err == nil {
					created++
				}
			}
			reader.Close()
			if shardErr {
				return
			}
		}

		took := time.Since(start).Milliseconds()
		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"took":    took,
			"total":   total,
			"created": created,
		})
	}
}
