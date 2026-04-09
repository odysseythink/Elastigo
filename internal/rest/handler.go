package rest

import (
	"github.com/odysseythink/Elastigo/internal/ilm"
	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/ingest"
	"github.com/odysseythink/Elastigo/internal/scroll"
	"github.com/odysseythink/Elastigo/internal/server"
	"github.com/odysseythink/Elastigo/internal/snapshot"
	"github.com/odysseythink/Elastigo/internal/watcher"
)

// RegisterAll registers all REST API route groups.
func RegisterAll(router *server.Router, indices *index.IndicesService, scrollStore *scroll.Store, ingestSvc *ingest.Service, repoSvc *snapshot.RepositoryService, ilmSvc *ilm.Service, watcherSvc *watcher.Service) {
	RegisterClusterAPI(router, indices)
	RegisterCatAPI(router, indices)
	RegisterStubAPIs(router)
	RegisterIndexAPI(router, indices)
	RegisterSearchAPI(router, indices, scrollStore)
	RegisterMSearchAPI(router, indices, scrollStore)
	RegisterMGetAPI(router, indices)
	RegisterScrollAPI(router, scrollStore)
	RegisterBulkAPI(router, indices, ingestSvc)
	RegisterDocumentAPI(router, indices, ingestSvc)
	RegisterCountAPI(router, indices)
	RegisterFieldCapsAPI(router, indices)
	RegisterAliasAPI(router, indices)
	RegisterReindexAPI(router, indices)
	RegisterUpdateByQueryAPI(router, indices)
	RegisterDeleteByQueryAPI(router, indices)
	RegisterTemplateAPI(router, indices)
	RegisterIngestAPI(router, ingestSvc)
	RegisterSnapshotAPI(router, indices, repoSvc)
	RegisterILMAPI(router, ilmSvc)
	RegisterAnalyzeAPI(router, indices)
	RegisterWatcherAPI(router, watcherSvc)
	RegisterSQLAPI(router)
}
