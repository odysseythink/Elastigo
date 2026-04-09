package rest

import (
	"net/http"

	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/mapping"
	"github.com/odysseythink/Elastigo/internal/server"
)

// RegisterFieldCapsAPI registers _field_caps and _resolve/index endpoints.
func RegisterFieldCapsAPI(router *server.Router, indices *index.IndicesService) {
	router.HandleFunc(http.MethodGet, "/_field_caps", handleFieldCaps(indices, ""))
	router.HandleFunc(http.MethodPost, "/_field_caps", handleFieldCaps(indices, ""))
	router.HandleFunc(http.MethodGet, "/{index}/_field_caps", handleFieldCapsWithIndex(indices))
	router.HandleFunc(http.MethodPost, "/{index}/_field_caps", handleFieldCapsWithIndex(indices))
	router.HandleFunc(http.MethodGet, "/_resolve/index/{pattern}", handleResolveIndex(indices))
}

func handleFieldCapsWithIndex(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		indexName := server.RouteParam(r, "index")
		handleFieldCaps(indices, indexName)(w, r)
	}
}

func handleFieldCaps(indices *index.IndicesService, indexName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Collect target index names.
		var targetNames []string
		if indexName != "" {
			if !indices.Exists(indexName) {
				WriteError(w, http.StatusNotFound, "index_not_found_exception",
					"no such index ["+indexName+"]")
				return
			}
			targetNames = []string{indexName}
		} else {
			targetNames = indices.List()
		}

		// Build field caps response.
		// fields: map[fieldName]map[typeName]fieldCapsEntry
		fields := make(map[string]map[string]interface{})

		for _, name := range targetNames {
			m, ok := indices.GetMapping(name)
			if !ok {
				continue
			}
			for fieldName, fieldDef := range m.Fields {
				typeName := fieldDef.Type.String()
				aggregatable := isAggregatable(fieldDef.Type)

				if _, exists := fields[fieldName]; !exists {
					fields[fieldName] = make(map[string]interface{})
				}
				fields[fieldName][typeName] = map[string]interface{}{
					"type":         typeName,
					"searchable":   true,
					"aggregatable": aggregatable,
				}
			}
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"indices": targetNames,
			"fields":  fields,
		})
	}
}

func handleResolveIndex(indices *index.IndicesService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		allNames := indices.List()

		indexList := make([]map[string]interface{}, 0, len(allNames))
		for _, name := range allNames {
			indexList = append(indexList, map[string]interface{}{
				"name":       name,
				"attributes": []string{"open"},
			})
		}

		WriteJSON(w, http.StatusOK, map[string]interface{}{
			"indices":      indexList,
			"aliases":      []interface{}{},
			"data_streams": []interface{}{},
		})
	}
}

// isAggregatable returns true for keyword and numeric types.
func isAggregatable(ft mapping.FieldType) bool {
	if ft == mapping.FieldTypeKeyword {
		return true
	}
	return ft.IsNumeric()
}
