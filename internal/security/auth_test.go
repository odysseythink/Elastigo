package security

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUserStore(t *testing.T) {
	store := NewUserStore()

	store.AddUser("alice", "password123", []string{"superuser"})

	if !store.Authenticate("alice", "password123") {
		t.Error("expected authenticate to succeed with correct password")
	}

	if store.Authenticate("alice", "wrongpassword") {
		t.Error("expected authenticate to fail with wrong password")
	}

	if store.Authenticate("nobody", "password123") {
		t.Error("expected authenticate to fail for unknown user")
	}
}

func TestUserStoreRoles(t *testing.T) {
	store := NewUserStore()
	store.AddUser("bob", "secret", []string{"viewer", "editor"})

	roles := store.GetRoles("bob")
	if len(roles) != 2 {
		t.Fatalf("expected 2 roles, got %d", len(roles))
	}
	if roles[0] != "viewer" || roles[1] != "editor" {
		t.Errorf("unexpected roles: %v", roles)
	}

	if store.GetRoles("nobody") != nil {
		t.Error("expected nil roles for unknown user")
	}
}

func TestDeleteUser(t *testing.T) {
	store := NewUserStore()
	store.AddUser("charlie", "pass", []string{"admin"})

	if !store.DeleteUser("charlie") {
		t.Error("expected DeleteUser to return true for existing user")
	}

	if store.DeleteUser("charlie") {
		t.Error("expected DeleteUser to return false after user deleted")
	}

	if store.Authenticate("charlie", "pass") {
		t.Error("expected deleted user to not authenticate")
	}

	users := store.ListUsers()
	for _, u := range users {
		if u == "charlie" {
			t.Error("deleted user still in ListUsers")
		}
	}
}

func TestAuthMiddlewareDisabled(t *testing.T) {
	// nil store -> auth disabled, all requests pass
	handler := AuthMiddleware(nil, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200 with nil store, got %d", rr.Code)
	}
}

func TestAuthMiddlewareEnabled(t *testing.T) {
	store := NewUserStore()
	store.AddUser("dave", "correctpassword", []string{"user"})

	handler := AuthMiddleware(store, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	t.Run("no credentials -> 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", rr.Code)
		}
	})

	t.Run("valid credentials -> 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.SetBasicAuth("dave", "correctpassword")
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rr.Code)
		}
	})

	t.Run("wrong password -> 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.SetBasicAuth("dave", "wrongpassword")
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", rr.Code)
		}
	})
}
