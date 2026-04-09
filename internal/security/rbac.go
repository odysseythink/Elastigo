package security

import "strings"

// Permission constants for cluster, index, and document operations.
const (
	PermReadSearch    = "indices:data/read/search"
	PermReadGet       = "indices:data/read/get"
	PermWriteIndex    = "indices:data/write/index"
	PermWriteDelete   = "indices:data/write/delete"
	PermWriteBulk     = "indices:data/write/bulk"
	PermAdminCreate   = "indices:admin/create"
	PermAdminDelete   = "indices:admin/delete"
	PermClusterHealth = "cluster:monitor/health"
	PermClusterAdmin  = "cluster:admin/settings"
	PermSecurityManage = "cluster:admin/security"
)

// rolePermissions maps built-in role names to their allowed permissions.
var rolePermissions = map[string][]string{
	"superuser": {
		PermReadSearch, PermReadGet,
		PermWriteIndex, PermWriteDelete, PermWriteBulk,
		PermAdminCreate, PermAdminDelete,
		PermClusterHealth, PermClusterAdmin, PermSecurityManage,
	},
	"editor": {
		PermReadSearch, PermReadGet,
		PermWriteIndex, PermWriteDelete, PermWriteBulk,
		PermAdminCreate, PermAdminDelete,
		PermClusterHealth,
	},
	"read_only": {
		PermReadSearch, PermReadGet,
		PermClusterHealth,
	},
	"ingest": {
		PermReadSearch, PermReadGet,
		PermWriteIndex, PermWriteBulk,
		PermClusterHealth,
	},
}

// RoleHasPermission returns true if the named role has the given permission.
func RoleHasPermission(role, permission string) bool {
	perms, ok := rolePermissions[role]
	if !ok {
		return false
	}
	for _, p := range perms {
		if p == permission {
			return true
		}
	}
	return false
}

// UserHasPermission returns true if any of the provided roles grants the permission.
func UserHasPermission(roles []string, permission string) bool {
	for _, role := range roles {
		if RoleHasPermission(role, permission) {
			return true
		}
	}
	return false
}

// ResolvePermission maps an HTTP method and request path to a permission constant.
func ResolvePermission(method, path string) string {
	// Security management.
	if strings.Contains(path, "/_security/") || strings.HasSuffix(path, "/_security") {
		return PermSecurityManage
	}

	// Cluster admin.
	if method == "PUT" && path == "/_cluster/settings" {
		return PermClusterAdmin
	}

	// Cluster health and cat endpoints.
	if path == "/_cluster/health" || strings.HasPrefix(path, "/_cat/") {
		return PermClusterHealth
	}

	// Bulk.
	if path == "/_bulk" || strings.HasSuffix(path, "/_bulk") {
		return PermWriteBulk
	}

	// Global read endpoints.
	globalReadSuffixes := []string{
		"/_search", "/_msearch", "/_count", "/_mget",
		"/_analyze", "/_sql", "/_field_caps",
	}
	for _, suffix := range globalReadSuffixes {
		if path == suffix {
			return PermReadSearch
		}
	}

	// Index-scoped search / count.
	if strings.HasSuffix(path, "/_search") || strings.HasSuffix(path, "/_count") {
		switch method {
		case "GET", "POST", "HEAD":
			return PermReadSearch
		}
	}

	// Document write: PUT/POST /{index}/_doc/{id} or /{index}/_doc
	if (method == "PUT" || method == "POST") && strings.Contains(path, "/_doc") {
		return PermWriteIndex
	}

	// Document delete.
	if method == "DELETE" && strings.Contains(path, "/_doc") {
		return PermWriteDelete
	}

	// Index admin: DELETE /{index} (no /_doc in path → whole-index delete).
	if method == "DELETE" {
		return PermAdminDelete
	}

	// Index creation: PUT /{index} — path has no slash after first segment.
	if method == "PUT" {
		// Paths like /my-index (single segment) indicate index creation.
		trimmed := strings.TrimPrefix(path, "/")
		if !strings.Contains(trimmed, "/") {
			return PermAdminCreate
		}
		return PermWriteIndex
	}

	// Default fallback.
	switch method {
	case "GET", "HEAD":
		return PermReadSearch
	default:
		return PermWriteIndex
	}
}
