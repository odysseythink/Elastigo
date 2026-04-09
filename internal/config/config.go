package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	HTTPPort      int
	TransportPort int
	DataDir       string
	NodeName      string
	ClusterName   string
	SeedHosts     []string
	NumShards     int
	NumReplicas   int

	// TLS settings
	TLSEnabled  bool
	TLSCertFile string
	TLSKeyFile  string

	// Basic auth settings
	AuthEnabled  bool
	AuthUsername string
	AuthPassword string
}

func Default() Config {
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "esgo-node-1"
	}
	return Config{
		HTTPPort:      9200,
		TransportPort: 9300,
		DataDir:       "data",
		NodeName:      hostname,
		ClusterName:   "elasticsearch",
		SeedHosts:     nil,
		NumShards:     1,
	}
}

func FromEnv() Config {
	cfg := Default()
	if v := os.Getenv("ESGO_HTTP_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			cfg.HTTPPort = port
		}
	}
	if v := os.Getenv("ESGO_TRANSPORT_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			cfg.TransportPort = port
		}
	}
	if v := os.Getenv("ESGO_DATA_DIR"); v != "" {
		cfg.DataDir = v
	}
	if v := os.Getenv("ESGO_NODE_NAME"); v != "" {
		cfg.NodeName = v
	}
	if v := os.Getenv("ESGO_CLUSTER_NAME"); v != "" {
		cfg.ClusterName = v
	}
	if v := os.Getenv("ESGO_SEED_HOSTS"); v != "" {
		parts := strings.Split(v, ",")
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				cfg.SeedHosts = append(cfg.SeedHosts, p)
			}
		}
	}
	if v := os.Getenv("ESGO_NUM_SHARDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.NumShards = n
		}
	}
	if v := os.Getenv("ESGO_NUM_REPLICAS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			cfg.NumReplicas = n
		}
	}
	// TLS
	if v := os.Getenv("ESGO_TLS_ENABLED"); v != "" {
		cfg.TLSEnabled, _ = strconv.ParseBool(v)
	}
	if v := os.Getenv("ESGO_TLS_CERT"); v != "" {
		cfg.TLSCertFile = v
	}
	if v := os.Getenv("ESGO_TLS_KEY"); v != "" {
		cfg.TLSKeyFile = v
	}
	// Basic auth
	if v := os.Getenv("ESGO_AUTH_ENABLED"); v != "" {
		cfg.AuthEnabled, _ = strconv.ParseBool(v)
	}
	if v := os.Getenv("ESGO_AUTH_USERNAME"); v != "" {
		cfg.AuthUsername = v
	}
	if v := os.Getenv("ESGO_AUTH_PASSWORD"); v != "" {
		cfg.AuthPassword = v
	}
	return cfg
}
