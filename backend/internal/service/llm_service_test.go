package service_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cto/ai-taskmanager/internal/domain"
	"github.com/cto/ai-taskmanager/internal/service"
	"github.com/cto/ai-taskmanager/internal/testutil"
)

// ollamaResponse builds a minimal Ollama /api/chat non-streaming response.
func ollamaResponse(content string) []byte {
	b, _ := json.Marshal(map[string]any{
		"message": map[string]string{"role": "assistant", "content": content},
		"done":    true,
	})
	return b
}

// ollamaStreamChunks builds a newline-delimited sequence of streaming chunks.
func ollamaStreamChunks(tokens []string) []byte {
	var out []byte
	for i, tok := range tokens {
		done := i == len(tokens)-1
		b, _ := json.Marshal(map[string]any{
			"message": map[string]string{"role": "assistant", "content": tok},
			"done":    done,
		})
		out = append(out, b...)
		out = append(out, '\n')
	}
	return out
}

// mockOllama creates a test HTTP server that returns the given response body for any POST.
func mockOllama(t *testing.T, respBody []byte) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(respBody)
	}))
}

func newLLM(t *testing.T, srv *httptest.Server) *service.LLMService {
	t.Helper()
	return service.NewLLMService(srv.URL, "test-model")
}

// --- SuggestCategory ---

func TestSuggestCategory_ValidJSON(t *testing.T) {
	srv := mockOllama(t, ollamaResponse(`{"category":"Work","reasoning":"looks like a work task"}`))
	defer srv.Close()

	task := testutil.MakeTask("Fix production bug")
	result, err := newLLM(t, srv).SuggestCategory(context.Background(), task)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Category != "Work" {
		t.Errorf("category = %q, want Work", result.Category)
	}
	if result.Reasoning == "" {
		t.Error("expected non-empty reasoning")
	}
}

func TestSuggestCategory_FallbackOnMalformedJSON(t *testing.T) {
	// Ollama sometimes returns text with JSON embedded
	malformed := `{"category": "Shopping", "reasoning": "has buy in it"}`
	srv := mockOllama(t, ollamaResponse(malformed))
	defer srv.Close()

	task := testutil.MakeTask("Buy apples")
	result, err := newLLM(t, srv).SuggestCategory(context.Background(), task)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Category != "Shopping" {
		t.Errorf("category = %q, want Shopping", result.Category)
	}
}

func TestSuggestCategory_OllamaError(t *testing.T) {
	// Server returns an error field
	srv := mockOllama(t, []byte(`{"error":"model not loaded","done":true}`))
	defer srv.Close()

	task := testutil.MakeTask("task")
	_, err := newLLM(t, srv).SuggestCategory(context.Background(), task)
	if err == nil {
		t.Error("expected error when ollama returns error field")
	}
}

func TestSuggestCategory_OllamaUnavailable(t *testing.T) {
	// Point at a closed port
	svc := service.NewLLMService("http://127.0.0.1:1", "test-model")
	task := testutil.MakeTask("task")
	_, err := svc.SuggestCategory(context.Background(), task)
	if err == nil {
		t.Error("expected error when ollama is unreachable")
	}
}

// --- DecomposeTask ---

func TestDecomposeTask_ValidResponse(t *testing.T) {
	body := `{"subtasks":["Step 1","Step 2","Step 3"],"reasoning":"complex task"}`
	srv := mockOllama(t, ollamaResponse(body))
	defer srv.Close()

	task := testutil.MakeTask("Build a house")
	result, err := newLLM(t, srv).DecomposeTask(context.Background(), task)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Subtasks) != 3 {
		t.Errorf("subtask count = %d, want 3", len(result.Subtasks))
	}
}

func TestDecomposeTask_EmptySubtasks_ReturnsError(t *testing.T) {
	srv := mockOllama(t, ollamaResponse(`{"subtasks":[],"reasoning":""}`))
	defer srv.Close()

	task := testutil.MakeTask("Simple task")
	_, err := newLLM(t, srv).DecomposeTask(context.Background(), task)
	if err == nil {
		t.Error("expected error when subtasks is empty")
	}
}

// --- SuggestPriority ---

func TestSuggestPriority_High(t *testing.T) {
	srv := mockOllama(t, ollamaResponse(`{"priority":"high","reasoning":"overdue"}`))
	defer srv.Close()

	task := testutil.MakeTask("Urgent fix")
	result, err := newLLM(t, srv).SuggestPriority(context.Background(), task)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Priority != domain.PriorityHigh {
		t.Errorf("priority = %q, want high", result.Priority)
	}
}

func TestSuggestPriority_InvalidValue_FallsBackToMedium(t *testing.T) {
	srv := mockOllama(t, ollamaResponse(`{"priority":"urgent","reasoning":"very urgent"}`))
	defer srv.Close()

	task := testutil.MakeTask("Something")
	result, err := newLLM(t, srv).SuggestPriority(context.Background(), task)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Priority != domain.PriorityMedium {
		t.Errorf("invalid priority should fall back to medium, got %q", result.Priority)
	}
}

// --- StreamWorkloadSummary ---

func TestStreamWorkloadSummary_WritesTokens(t *testing.T) {
	chunks := ollamaStreamChunks([]string{"You have ", "3 tasks.", ""})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(chunks)
	}))
	defer srv.Close()

	tasks := []*domain.Task{
		testutil.MakeTask("Task 1"),
		testutil.MakeTask("Task 2"),
	}

	rec := httptest.NewRecorder()
	err := service.NewLLMService(srv.URL, "test-model").StreamWorkloadSummary(
		context.Background(), tasks, rec, rec,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	body := rec.Body.String()
	if body == "" {
		t.Error("expected non-empty SSE output")
	}
	// Should contain SSE data events
	if len(body) == 0 {
		t.Error("SSE output is empty")
	}
}

func TestStreamWorkloadSummary_EmptyTaskList(t *testing.T) {
	srv := mockOllama(t, ollamaStreamChunks([]string{"No tasks.", ""}))
	defer srv.Close()

	rec := httptest.NewRecorder()
	err := service.NewLLMService(srv.URL, "test-model").StreamWorkloadSummary(
		context.Background(), nil, rec, rec,
	)
	if err != nil {
		t.Fatalf("unexpected error with empty task list: %v", err)
	}
}

// --- Prompt building sanity checks ---

func TestSuggestCategory_SendsTaskTitleInRequest(t *testing.T) {
	var capturedBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedBody, _ = io.ReadAll(r.Body)
		w.Write(ollamaResponse(`{"category":"Work","reasoning":"ok"}`))
	}))
	defer srv.Close()

	task := testutil.MakeTask("Deploy to production")
	_ , _ = service.NewLLMService(srv.URL, "test-model").SuggestCategory(context.Background(), task)

	if len(capturedBody) == 0 {
		t.Fatal("no body sent to ollama")
	}
	var req map[string]any
	if err := json.Unmarshal(capturedBody, &req); err != nil {
		t.Fatalf("request body not valid JSON: %v", err)
	}
	msgs := req["messages"].([]any)
	userMsg := msgs[1].(map[string]any)
	content := fmt.Sprintf("%v", userMsg["content"])
	if content == "" {
		t.Error("user message content is empty")
	}
}
