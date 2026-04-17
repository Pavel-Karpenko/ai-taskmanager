package handler_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cto/ai-taskmanager/internal/domain"
	"github.com/cto/ai-taskmanager/internal/handler"
	"github.com/cto/ai-taskmanager/internal/service"
	"github.com/cto/ai-taskmanager/internal/testutil"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const testJWTSecret = "test-secret-for-handler-tests"

// signTestToken creates a valid superadmin JWT for use in tests.
func signTestToken(t *testing.T) string {
	t.Helper()
	claims := &service.Claims{
		UserID: "test-superadmin-id",
		Role:   domain.RoleSuperAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testJWTSecret))
	if err != nil {
		t.Fatalf("sign test token: %v", err)
	}
	return tok
}

// setupRouter wires together mock repo → real service → real handler → Chi router.
// All requests from this router automatically carry a valid superadmin Bearer token.
func setupRouter(t *testing.T) (http.Handler, *testutil.MockTaskRepo) {
	t.Helper()
	repo := testutil.NewMockTaskRepo()
	taskSvc := service.NewTaskService(repo)
	llmSvc := service.NewLLMService("http://127.0.0.1:1", "test-model") // won't be called
	taskH := handler.NewTaskHandler(taskSvc)
	llmH := handler.NewLLMHandler(taskSvc, llmSvc)
	// nil UserRepo is safe: only ParseToken (no DB) is exercised in task tests
	authSvc := service.NewAuthService(nil, testJWTSecret)
	authH := handler.NewAuthHandler(authSvc)
	router := handler.NewRouter(taskH, llmH, authH, authSvc)

	// Wrap router to auto-inject auth token so existing tests don't need changes.
	token := signTestToken(t)
	authed := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		router.ServeHTTP(w, r)
	})
	return authed, repo
}

func newAuthRequest(t *testing.T, method, path string, body any, token string) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

func doReq(t *testing.T, router http.Handler, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	return rr
}

func do(t *testing.T, router http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	return rr
}

func decodeJSON(t *testing.T, rr *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.NewDecoder(rr.Body).Decode(v); err != nil {
		t.Fatalf("failed to decode JSON: %v (body: %s)", err, rr.Body.String())
	}
}

// --- GET /api/v1/tasks ---

func TestList_EmptyReturns200(t *testing.T) {
	router, _ := setupRouter(t)
	rr := do(t, router, http.MethodGet, "/api/v1/tasks/", nil)

	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rr.Code)
	}
	var resp map[string]any
	decodeJSON(t, rr, &resp)
	tasks := resp["tasks"].([]any)
	if len(tasks) != 0 {
		t.Errorf("expected empty tasks, got %d", len(tasks))
	}
}

func TestList_WithTasksReturns200(t *testing.T) {
	router, repo := setupRouter(t)
	repo.Seed(testutil.MakeTask("Alpha"), testutil.MakeTask("Beta"))

	rr := do(t, router, http.MethodGet, "/api/v1/tasks/", nil)
	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rr.Code)
	}
	var resp map[string]any
	decodeJSON(t, rr, &resp)
	if int(resp["total"].(float64)) != 2 {
		t.Errorf("total = %v, want 2", resp["total"])
	}
}

func TestList_FilterByStatus(t *testing.T) {
	router, repo := setupRouter(t)
	repo.Seed(
		testutil.MakeTask("done", testutil.WithStatus(domain.StatusDone)),
		testutil.MakeTask("pending"),
	)

	rr := do(t, router, http.MethodGet, "/api/v1/tasks/?status=done", nil)
	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rr.Code)
	}
	var resp map[string]any
	decodeJSON(t, rr, &resp)
	if int(resp["total"].(float64)) != 1 {
		t.Errorf("total = %v, want 1 (status filter)", resp["total"])
	}
}

func TestList_SearchQuery(t *testing.T) {
	router, repo := setupRouter(t)
	repo.Seed(testutil.MakeTask("Buy groceries"), testutil.MakeTask("Call bank"))

	rr := do(t, router, http.MethodGet, "/api/v1/tasks/?q=grocer", nil)
	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rr.Code)
	}
	var resp map[string]any
	decodeJSON(t, rr, &resp)
	if int(resp["total"].(float64)) != 1 {
		t.Errorf("total = %v, want 1 (search)", resp["total"])
	}
}

// --- POST /api/v1/tasks ---

func TestCreate_Returns201(t *testing.T) {
	router, _ := setupRouter(t)
	rr := do(t, router, http.MethodPost, "/api/v1/tasks/", map[string]any{
		"title":    "New task",
		"priority": "high",
		"status":   "pending",
	})

	if rr.Code != http.StatusCreated {
		t.Errorf("status = %d, want 201 (body: %s)", rr.Code, rr.Body.String())
	}
	var task domain.Task
	decodeJSON(t, rr, &task)
	if task.Title != "New task" {
		t.Errorf("title = %q", task.Title)
	}
	if task.ID == uuid.Nil {
		t.Error("expected non-nil task ID")
	}
}

func TestCreate_EmptyTitle_Returns400(t *testing.T) {
	router, _ := setupRouter(t)
	rr := do(t, router, http.MethodPost, "/api/v1/tasks/", map[string]any{"title": ""})
	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}
}

func TestCreate_InvalidJSON_Returns400(t *testing.T) {
	router, _ := setupRouter(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks/", bytes.NewBufferString("not-json"))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}
}

// --- GET /api/v1/tasks/:id ---

func TestGet_Found_Returns200(t *testing.T) {
	router, repo := setupRouter(t)
	seeded := testutil.MakeTask("My task")
	repo.Seed(seeded)

	rr := do(t, router, http.MethodGet, fmt.Sprintf("/api/v1/tasks/%s/", seeded.ID), nil)
	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rr.Code)
	}
}

func TestGet_NotFound_Returns404(t *testing.T) {
	router, _ := setupRouter(t)
	rr := do(t, router, http.MethodGet, fmt.Sprintf("/api/v1/tasks/%s/", uuid.New()), nil)
	if rr.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rr.Code)
	}
}

func TestGet_InvalidUUID_Returns400(t *testing.T) {
	router, _ := setupRouter(t)
	rr := do(t, router, http.MethodGet, "/api/v1/tasks/not-a-uuid/", nil)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rr.Code)
	}
}

// --- PATCH /api/v1/tasks/:id ---

func TestUpdate_Returns200(t *testing.T) {
	router, repo := setupRouter(t)
	seeded := testutil.MakeTask("Old")
	repo.Seed(seeded)

	rr := do(t, router, http.MethodPatch, fmt.Sprintf("/api/v1/tasks/%s/", seeded.ID), map[string]any{
		"title": "Updated",
	})
	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200 (body: %s)", rr.Code, rr.Body.String())
	}
	var task domain.Task
	decodeJSON(t, rr, &task)
	if task.Title != "Updated" {
		t.Errorf("title = %q, want Updated", task.Title)
	}
}

func TestUpdate_NotFound_Returns404(t *testing.T) {
	router, _ := setupRouter(t)
	rr := do(t, router, http.MethodPatch, fmt.Sprintf("/api/v1/tasks/%s/", uuid.New()), map[string]any{
		"title": "x",
	})
	if rr.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rr.Code)
	}
}

// --- DELETE /api/v1/tasks/:id ---

func TestDelete_Returns204(t *testing.T) {
	router, repo := setupRouter(t)
	seeded := testutil.MakeTask("Delete me")
	repo.Seed(seeded)

	rr := do(t, router, http.MethodDelete, fmt.Sprintf("/api/v1/tasks/%s/", seeded.ID), nil)
	if rr.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", rr.Code)
	}
	if repo.Len() != 0 {
		t.Error("task was not deleted from repo")
	}
}

func TestDelete_NotFound_Returns404(t *testing.T) {
	router, _ := setupRouter(t)
	rr := do(t, router, http.MethodDelete, fmt.Sprintf("/api/v1/tasks/%s/", uuid.New()), nil)
	if rr.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rr.Code)
	}
}

// --- user-scoped task filtering ---

func TestList_UserRole_SeesOnlyOwnTasks(t *testing.T) {
	repo := testutil.NewMockTaskRepo()
	ownerID := "user-1"
	otherID := "user-2"
	repo.Seed(
		testutil.MakeTask("My task", testutil.WithUserID(ownerID)),
		testutil.MakeTask("Someone else's task", testutil.WithUserID(otherID)),
	)

	taskSvc := service.NewTaskService(repo)
	llmSvc := service.NewLLMService("http://127.0.0.1:1", "test-model")
	authSvc := service.NewAuthService(nil, testJWTSecret)
	taskH := handler.NewTaskHandler(taskSvc)
	llmH := handler.NewLLMHandler(taskSvc, llmSvc)
	authH := handler.NewAuthHandler(authSvc)
	router := handler.NewRouter(taskH, llmH, authH, authSvc)

	// Sign a regular-user token for ownerID
	userClaims := &service.Claims{
		UserID: ownerID,
		Role:   domain.RoleUser,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	userToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, userClaims).SignedString([]byte(testJWTSecret))
	if err != nil {
		t.Fatalf("sign user token: %v", err)
	}

	req := newAuthRequest(t, http.MethodGet, "/api/v1/tasks/", nil, userToken)
	rr := doReq(t, router, req)
	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rr.Code)
	}
	var resp map[string]any
	decodeJSON(t, rr, &resp)
	if int(resp["total"].(float64)) != 1 {
		t.Errorf("total = %v, want 1 (user sees only own tasks)", resp["total"])
	}
}

func TestList_SuperAdminRole_SeesAllTasks(t *testing.T) {
	repo := testutil.NewMockTaskRepo()
	repo.Seed(
		testutil.MakeTask("Task A", testutil.WithUserID("user-1")),
		testutil.MakeTask("Task B", testutil.WithUserID("user-2")),
	)

	taskSvc := service.NewTaskService(repo)
	llmSvc := service.NewLLMService("http://127.0.0.1:1", "test-model")
	authSvc := service.NewAuthService(nil, testJWTSecret)
	taskH := handler.NewTaskHandler(taskSvc)
	llmH := handler.NewLLMHandler(taskSvc, llmSvc)
	authH := handler.NewAuthHandler(authSvc)
	router := handler.NewRouter(taskH, llmH, authH, authSvc)

	req := newAuthRequest(t, http.MethodGet, "/api/v1/tasks/", nil, signTestToken(t))
	rr := doReq(t, router, req)
	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rr.Code)
	}
	var resp map[string]any
	decodeJSON(t, rr, &resp)
	if int(resp["total"].(float64)) != 2 {
		t.Errorf("total = %v, want 2 (superadmin sees all)", resp["total"])
	}
}

// --- /health ---

func TestHealth_Returns200(t *testing.T) {
	router, _ := setupRouter(t)
	rr := do(t, router, http.MethodGet, "/health", nil)
	if rr.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rr.Code)
	}
}

// --- error response format ---

func TestErrorResponse_HasErrorField(t *testing.T) {
	router, _ := setupRouter(t)
	rr := do(t, router, http.MethodGet, fmt.Sprintf("/api/v1/tasks/%s/", uuid.New()), nil)

	var resp map[string]any
	decodeJSON(t, rr, &resp)
	if _, ok := resp["error"]; !ok {
		t.Errorf("error response missing 'error' field: %v", resp)
	}
}
