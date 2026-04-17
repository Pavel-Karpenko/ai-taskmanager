package handler_test

import (
	"net/http"
	"testing"

	"github.com/cto/ai-taskmanager/internal/domain"
	"github.com/cto/ai-taskmanager/internal/handler"
	"github.com/cto/ai-taskmanager/internal/service"
	"github.com/cto/ai-taskmanager/internal/testutil"
)

// setupAuthRouter creates a router backed by mock repositories.
// Unlike setupRouter (task tests), this one does NOT auto-inject a token,
// so callers can control auth state per test.
func setupAuthRouter(t *testing.T) (http.Handler, *testutil.MockUserRepo) {
	t.Helper()
	userRepo := testutil.NewMockUserRepo()
	taskRepo := testutil.NewMockTaskRepo()
	taskSvc := service.NewTaskService(taskRepo)
	llmSvc := service.NewLLMService("http://127.0.0.1:1", "test-model")
	authSvc := service.NewAuthService(userRepo, testJWTSecret)
	taskH := handler.NewTaskHandler(taskSvc)
	llmH := handler.NewLLMHandler(taskSvc, llmSvc)
	authH := handler.NewAuthHandler(authSvc)
	return handler.NewRouter(taskH, llmH, authH, authSvc), userRepo
}

// ── GET /api/v1/auth/status ───────────────────────────────────────────────────

func TestAuthStatus_NotInitialized(t *testing.T) {
	router, _ := setupAuthRouter(t)
	rr := do(t, router, http.MethodGet, "/api/v1/auth/status", nil)
	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rr.Code)
	}
	var resp map[string]any
	decodeJSON(t, rr, &resp)
	if resp["initialized"] != false {
		t.Errorf("initialized = %v, want false", resp["initialized"])
	}
}

func TestAuthStatus_Initialized(t *testing.T) {
	router, userRepo := setupAuthRouter(t)
	userRepo.SeedUser(&domain.User{
		ID: "1", Username: "admin", Email: "admin@test.com",
		PasswordHash: "x", Role: domain.RoleSuperAdmin,
	})
	rr := do(t, router, http.MethodGet, "/api/v1/auth/status", nil)
	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rr.Code)
	}
	var resp map[string]any
	decodeJSON(t, rr, &resp)
	if resp["initialized"] != true {
		t.Errorf("initialized = %v, want true", resp["initialized"])
	}
}

// ── POST /api/v1/auth/setup ───────────────────────────────────────────────────

func TestAuthSetup_Success_Returns201(t *testing.T) {
	router, _ := setupAuthRouter(t)
	rr := do(t, router, http.MethodPost, "/api/v1/auth/setup", map[string]any{
		"username": "admin", "email": "admin@test.com", "password": "secret123",
	})
	if rr.Code != http.StatusCreated {
		t.Errorf("status = %d, want 201 (body: %s)", rr.Code, rr.Body.String())
	}
	var resp map[string]any
	decodeJSON(t, rr, &resp)
	if resp["token"] == nil || resp["token"] == "" {
		t.Error("expected token in response")
	}
}

func TestAuthSetup_AlreadyInitialized_Returns409(t *testing.T) {
	router, userRepo := setupAuthRouter(t)
	userRepo.SeedUser(&domain.User{
		ID: "1", Username: "admin", Email: "admin@test.com",
		PasswordHash: "x", Role: domain.RoleSuperAdmin,
	})
	rr := do(t, router, http.MethodPost, "/api/v1/auth/setup", map[string]any{
		"username": "admin2", "email": "admin2@test.com", "password": "secret123",
	})
	if rr.Code != http.StatusConflict {
		t.Errorf("status = %d, want 409", rr.Code)
	}
}

func TestAuthSetup_InvalidInput_Returns400(t *testing.T) {
	router, _ := setupAuthRouter(t)
	rr := do(t, router, http.MethodPost, "/api/v1/auth/setup", map[string]any{
		"username": "", "email": "admin@test.com", "password": "secret123",
	})
	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}
}

// ── POST /api/v1/auth/register ────────────────────────────────────────────────

func TestAuthRegister_Success_Returns201(t *testing.T) {
	router, _ := setupAuthRouter(t)
	rr := do(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"username": "alice", "email": "alice@test.com", "password": "secret123",
	})
	if rr.Code != http.StatusCreated {
		t.Errorf("status = %d, want 201 (body: %s)", rr.Code, rr.Body.String())
	}
	var resp map[string]any
	decodeJSON(t, rr, &resp)
	user := resp["user"].(map[string]any)
	if user["role"] != "user" {
		t.Errorf("role = %v, want user", user["role"])
	}
}

func TestAuthRegister_DuplicateEmail_Returns409(t *testing.T) {
	router, _ := setupAuthRouter(t)
	do(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"username": "alice", "email": "alice@test.com", "password": "secret123",
	})
	rr := do(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"username": "alice2", "email": "alice@test.com", "password": "secret123",
	})
	if rr.Code != http.StatusConflict {
		t.Errorf("status = %d, want 409", rr.Code)
	}
}

// ── POST /api/v1/auth/login ───────────────────────────────────────────────────

func TestAuthLogin_ValidCredentials_Returns200(t *testing.T) {
	router, _ := setupAuthRouter(t)
	do(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"username": "bob", "email": "bob@test.com", "password": "secret123",
	})
	rr := do(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email": "bob@test.com", "password": "secret123",
	})
	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200 (body: %s)", rr.Code, rr.Body.String())
	}
	var resp map[string]any
	decodeJSON(t, rr, &resp)
	if resp["token"] == nil || resp["token"] == "" {
		t.Error("expected token in login response")
	}
}

func TestAuthLogin_WrongPassword_Returns401(t *testing.T) {
	router, _ := setupAuthRouter(t)
	do(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"username": "bob", "email": "bob@test.com", "password": "secret123",
	})
	rr := do(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email": "bob@test.com", "password": "wrongpassword",
	})
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rr.Code)
	}
}

func TestAuthLogin_UnknownEmail_Returns401(t *testing.T) {
	router, _ := setupAuthRouter(t)
	rr := do(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email": "nobody@test.com", "password": "secret123",
	})
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rr.Code)
	}
}

// ── GET /api/v1/auth/me ───────────────────────────────────────────────────────

func TestAuthMe_WithValidToken_Returns200(t *testing.T) {
	router, _ := setupAuthRouter(t)
	// Register and login to get a real token
	do(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"username": "carol", "email": "carol@test.com", "password": "secret123",
	})
	loginRR := do(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email": "carol@test.com", "password": "secret123",
	})
	var loginResp map[string]any
	decodeJSON(t, loginRR, &loginResp)
	token := loginResp["token"].(string)

	// Call /me with the token
	req := newAuthRequest(t, http.MethodGet, "/api/v1/auth/me", nil, token)
	rr := doReq(t, router, req)
	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200 (body: %s)", rr.Code, rr.Body.String())
	}
	var user map[string]any
	decodeJSON(t, rr, &user)
	if user["username"] != "carol" {
		t.Errorf("username = %v, want carol", user["username"])
	}
}

func TestAuthMe_NoToken_Returns401(t *testing.T) {
	router, _ := setupAuthRouter(t)
	rr := do(t, router, http.MethodGet, "/api/v1/auth/me", nil)
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rr.Code)
	}
}

func TestAuthMe_InvalidToken_Returns401(t *testing.T) {
	router, _ := setupAuthRouter(t)
	req := newAuthRequest(t, http.MethodGet, "/api/v1/auth/me", nil, "not.a.valid.jwt")
	rr := doReq(t, router, req)
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rr.Code)
	}
}

// ── Protected task routes require auth ───────────────────────────────────────

func TestTasksRoute_NoToken_Returns401(t *testing.T) {
	router, _ := setupAuthRouter(t)
	rr := do(t, router, http.MethodGet, "/api/v1/tasks/", nil)
	if rr.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rr.Code)
	}
}
