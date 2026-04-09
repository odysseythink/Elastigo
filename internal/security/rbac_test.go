package security

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRolePermissions(t *testing.T) {
	// superuser has all permissions.
	allPerms := []string{
		PermReadSearch, PermReadGet,
		PermWriteIndex, PermWriteDelete, PermWriteBulk,
		PermAdminCreate, PermAdminDelete,
		PermClusterHealth, PermClusterAdmin, PermSecurityManage,
	}
	for _, perm := range allPerms {
		if !RoleHasPermission("superuser", perm) {
			t.Errorf("superuser should have permission %q", perm)
		}
	}

	// read_only has read permissions.
	if !RoleHasPermission("read_only", PermReadSearch) {
		t.Error("read_only should have PermReadSearch")
	}
	if !RoleHasPermission("read_only", PermReadGet) {
		t.Error("read_only should have PermReadGet")
	}
	// read_only must NOT have write permissions.
	for _, perm := range []string{PermWriteIndex, PermWriteDelete, PermWriteBulk, PermAdminCreate, PermAdminDelete} {
		if RoleHasPermission("read_only", perm) {
			t.Errorf("read_only should NOT have permission %q", perm)
		}
	}

	// editor has write but NOT cluster admin.
	if !RoleHasPermission("editor", PermWriteIndex) {
		t.Error("editor should have PermWriteIndex")
	}
	if RoleHasPermission("editor", PermClusterAdmin) {
		t.Error("editor should NOT have PermClusterAdmin")
	}
	if RoleHasPermission("editor", PermSecurityManage) {
		t.Error("editor should NOT have PermSecurityManage")
	}

	// Unknown role has no permissions.
	if RoleHasPermission("unknown_role", PermReadSearch) {
		t.Error("unknown_role should have no permissions")
	}
}

func TestResolvePermission(t *testing.T) {
	cases := []struct {
		method string
		path   string
		want   string
	}{
		{"GET", "/_search", PermReadSearch},
		{"POST", "/_msearch", PermReadSearch},
		{"GET", "/_count", PermReadSearch},
		{"POST", "/_mget", PermReadSearch},
		{"GET", "/_analyze", PermReadSearch},
		{"POST", "/_sql", PermReadSearch},
		{"GET", "/_field_caps", PermReadSearch},
		{"GET", "/my-index/_search", PermReadSearch},
		{"POST", "/my-index/_search", PermReadSearch},
		{"GET", "/my-index/_count", PermReadSearch},
		{"PUT", "/my-index/_doc/1", PermWriteIndex},
		{"POST", "/my-index/_doc", PermWriteIndex},
		{"DELETE", "/my-index/_doc/1", PermWriteDelete},
		{"POST", "/_bulk", PermWriteBulk},
		{"POST", "/my-index/_bulk", PermWriteBulk},
		{"PUT", "/my-index", PermAdminCreate},
		{"DELETE", "/my-index", PermAdminDelete},
		{"GET", "/_cluster/health", PermClusterHealth},
		{"GET", "/_cat/indices", PermClusterHealth},
		{"PUT", "/_cluster/settings", PermClusterAdmin},
		{"GET", "/_security/user", PermSecurityManage},
		{"PUT", "/_security/user/alice", PermSecurityManage},
		{"GET", "/some-index", PermReadSearch},
		{"HEAD", "/some-index", PermReadSearch},
		{"POST", "/some-index/_update", PermWriteIndex},
	}

	for _, tc := range cases {
		got := ResolvePermission(tc.method, tc.path)
		if got != tc.want {
			t.Errorf("ResolvePermission(%q, %q) = %q; want %q", tc.method, tc.path, got, tc.want)
		}
	}
}

func TestRBACMiddleware(t *testing.T) {
	store := NewUserStore()
	store.AddUser("admin", "adminpass", []string{"superuser"})
	store.AddUser("viewer", "viewpass", []string{"read_only"})

	// Simple handler that always returns 200.
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	wrapped := RBACMiddleware(store, handler)

	// admin can search (200).
	t.Run("admin_can_search", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/_search", nil)
		req.SetBasicAuth("admin", "adminpass")
		w := httptest.NewRecorder()
		wrapped.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", w.Code)
		}
	})

	// viewer can search (200).
	t.Run("viewer_can_search", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/_search", nil)
		req.SetBasicAuth("viewer", "viewpass")
		w := httptest.NewRecorder()
		wrapped.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", w.Code)
		}
	})

	// viewer cannot write (403).
	t.Run("viewer_cannot_write", func(t *testing.T) {
		req := httptest.NewRequest("PUT", "/my-index/_doc/1", nil)
		req.SetBasicAuth("viewer", "viewpass")
		w := httptest.NewRecorder()
		wrapped.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Errorf("expected 403, got %d", w.Code)
		}
	})

	// Missing credentials → 401.
	t.Run("no_auth_returns_401", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/_search", nil)
		w := httptest.NewRecorder()
		wrapped.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", w.Code)
		}
	})

	// Wrong password → 401.
	t.Run("bad_password_returns_401", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/_search", nil)
		req.SetBasicAuth("admin", "wrongpass")
		w := httptest.NewRecorder()
		wrapped.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", w.Code)
		}
	})

	// nil store → pass through.
	t.Run("nil_store_passes_through", func(t *testing.T) {
		noAuthMiddleware := RBACMiddleware(nil, handler)
		req := httptest.NewRequest("DELETE", "/my-index", nil)
		w := httptest.NewRecorder()
		noAuthMiddleware.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("expected 200 with nil store, got %d", w.Code)
		}
	})
}
