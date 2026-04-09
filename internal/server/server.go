package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/odysseythink/Elastigo/internal/cluster"
	"github.com/odysseythink/Elastigo/internal/config"
	"github.com/odysseythink/Elastigo/internal/discovery"
	"github.com/odysseythink/Elastigo/internal/ilm"
	"github.com/odysseythink/Elastigo/internal/index"
	"github.com/odysseythink/Elastigo/internal/ingest"
	"github.com/odysseythink/Elastigo/internal/replication"
	"github.com/odysseythink/Elastigo/internal/scroll"
	"github.com/odysseythink/Elastigo/internal/security"
	"github.com/odysseythink/Elastigo/internal/snapshot"
	"github.com/odysseythink/Elastigo/internal/transport"
	"github.com/odysseythink/Elastigo/internal/watcher"
)

// Server wires together the HTTP server, router, and indices service.
type Server struct {
	cfg             config.Config
	router          *Router
	httpSrv         *http.Server
	transportSrv    *http.Server
	Indices         *index.IndicesService
	TransportServer *transport.TransportServer
	Discovery       *discovery.Discovery
	UserStore       *security.UserStore
	ScrollStore     *scroll.Store
	IngestService   *ingest.Service
	SnapshotService *snapshot.RepositoryService
	ILMService      *ilm.Service
	WatcherService  *watcher.Service
}

// New creates a Server with the given config.
func New(cfg config.Config) *Server {
	// Build a stable local node ID from hostname + pid.
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "localhost"
	}
	nodeID := hostname + "-" + strconv.Itoa(os.Getpid())

	indices := index.NewIndicesServiceWithConfig(cfg.DataDir, cfg.ClusterName, nodeID)
	if cfg.NumShards > 0 {
		indices.DefaultShards = cfg.NumShards
	}
	if cfg.NumReplicas >= 0 {
		indices.DefaultReplicas = cfg.NumReplicas
	}

	router := NewRouter()

	// Set up auth if enabled.
	var userStore *security.UserStore
	if cfg.AuthEnabled {
		userStore = security.NewUserStore()
		if cfg.AuthUsername != "" && cfg.AuthPassword != "" {
			userStore.AddUser(cfg.AuthUsername, cfg.AuthPassword, []string{"superuser"})
		}
	}

	httpSrv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler: security.RBACMiddleware(userStore, router),
	}

	// Transport server.
	ts := transport.NewTransportServer(indices.ClusterState, nodeID)
	ts.SetIndexLookup(indices)
	transportSrv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.TransportPort),
		Handler: ts.Handler(),
	}

	// Discovery.
	localNode := cluster.NodeInfo{
		ID:            nodeID,
		Name:          cfg.NodeName,
		Host:          hostname,
		HTTPPort:      cfg.HTTPPort,
		TransportPort: cfg.TransportPort,
		Roles:         []cluster.NodeRole{cluster.RoleMaster, cluster.RoleData, cluster.RoleIngest},
	}
	discoveryCfg := discovery.Config{
		SeedHosts: cfg.SeedHosts,
		LocalNode: localNode,
	}
	client := transport.NewTransportClient()
	disc := discovery.New(discoveryCfg, indices.ClusterState, client)

	// Replicator.
	replicator := replication.NewReplicator(indices.ClusterState, nodeID, client)
	indices.SetReplicator(replicator)

	scrollStore := scroll.NewStore()
	ingestService := ingest.NewService()
	snapshotService := snapshot.NewRepositoryService()
	ilmService := ilm.NewService()
	watcherService := watcher.NewService()

	return &Server{
		cfg:             cfg,
		router:          router,
		httpSrv:         httpSrv,
		transportSrv:    transportSrv,
		Indices:         indices,
		TransportServer: ts,
		Discovery:       disc,
		UserStore:       userStore,
		ScrollStore:     scrollStore,
		IngestService:   ingestService,
		SnapshotService: snapshotService,
		ILMService:      ilmService,
		WatcherService:  watcherService,
	}
}

// Router returns the underlying Router so that handlers can be registered.
func (s *Server) Router() *Router {
	return s.router
}

// Start begins listening and serving HTTP requests and starts the transport
// server plus discovery bootstrap.
func (s *Server) Start() error {
	// Run discovery bootstrap (non-blocking).
	s.Discovery.Bootstrap()

	tlsEnabled := s.cfg.TLSEnabled && s.cfg.TLSCertFile != "" && s.cfg.TLSKeyFile != ""

	// Start the internal transport server in the background.
	go func() {
		var err error
		if tlsEnabled {
			err = s.transportSrv.ListenAndServeTLS(s.cfg.TLSCertFile, s.cfg.TLSKeyFile)
		} else {
			err = s.transportSrv.ListenAndServe()
		}
		if err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "esgo: transport server error: %v\n", err)
		}
	}()

	if tlsEnabled {
		return s.httpSrv.ListenAndServeTLS(s.cfg.TLSCertFile, s.cfg.TLSKeyFile)
	}
	return s.httpSrv.ListenAndServe()
}

// Shutdown closes all indices and gracefully shuts down both HTTP servers.
func (s *Server) Shutdown(ctx context.Context) error {
	s.Indices.Close()
	if s.ScrollStore != nil {
		s.ScrollStore.Close()
	}
	_ = s.transportSrv.Shutdown(ctx)
	return s.httpSrv.Shutdown(ctx)
}
