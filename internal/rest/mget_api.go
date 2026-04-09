package rest

import (
	"encoding/json"
	"net/http"

	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterMGetAPI registers the _mget endpoints.
func RegisterMGetAPI(router *server.Router, indices *index.IndicesService) {
	router.HandleFunc(http.MethodPost, "/_mget", handleMGet(indices, ""))
	router.HandleFunc(http.MethodGet, "/_mget", handleMGet(indices, ""))
	router.HandleFunc(http.MethodPost, "/{index}/_mget", handleMGetWithIndex(indices))
	router.HandleFunc(http.MethodGet, "/{index}/_mget", handleMGetWithIndex(indices))
}

func handleMGetWithIndex(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")
		handleMGet(indices, indexName)(w, r)
	}
}

func handleMGet(indices *index.IndicesService, defaultIndex string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			WriteError(w, http.StatusBadRequest, "parse_exception", "failed to parse request body: "+err.Error())
			return
		}

		type docRequest struct {
			index string
			id    string
		}

		var docRequests []docRequest

		// Handle {"docs": [{"_index": "...", "_id": "..."}]} form.
		if docsRaw, ok := body["docs"]; ok {
			if docsSlice, ok := docsRaw.([]interface{}); ok {
				for _, d := range docsSlice {
					if docMap, ok := d.(map[string]interface{}); ok {
						docIndex := defaultIndex
						if v, ok := docMap["_index"].(string); ok && v != "" {
							docIndex = v
						}
						docID, _ := docMap["_id"].(string)
						docRequests = append(docRequests, docRequest{index: docIndex, id: docID})
					}
				}
			}
		} else if idsRaw, ok := body["ids"]; ok {
			// Handle {"ids": ["id1","id2"]} form with default index.
			if idsSlice, ok := idsRaw.([]interface{}); ok {
				for _, idRaw := range idsSlice {
					if id, ok := idRaw.(string); ok {
						docRequests = append(docRequests, docRequest{index: defaultIndex, id: id})
					}
				}
			}
		}

		// Fetch each document.
		var docs []map[string]interface{}
		for _, req := range docRequests {
			if req.index == "" {
				docs = append(docs, map[string]interface{}{
					"_index": req.index,
					"_id":    req.id,
					"found":  false,
					"error": map[string]interface{}{
						"type":   "index_not_found_exception",
						"reason": "no index specified",
					},
				})
				continue
			}

			si, ok := indices.Get(req.index)
			if !ok {
				docs = append(docs, map[string]interface{}{
					"_index": req.index,
					"_id":    req.id,
					"found":  false,
					"error": map[string]interface{}{
						"type":   "index_not_found_exception",
						"reason": "no such index [" + req.index + "]",
					},
				})
				continue
			}

			doc, err := si.Get(req.id)
			if err != nil {
				docs = append(docs, map[string]interface{}{
					"_index": req.index,
					"_id":    req.id,
					"found":  false,
					"error": map[string]interface{}{
						"type":   "internal_error",
						"reason": err.Error(),
					},
				})
				continue
			}

			if doc == nil {
				docs = append(docs, map[string]interface{}{
					"_index": req.index,
					"_id":    req.id,
					"found":  false,
				})
				continue
			}

			docs = append(docs, map[string]interface{}{
				"_index":   req.index,
				"_id":      doc.ID,
				"_version": doc.Version,
				"found":    true,
				"_source":  doc.Source,
			})
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"docs": docs,
		})
	}
}
