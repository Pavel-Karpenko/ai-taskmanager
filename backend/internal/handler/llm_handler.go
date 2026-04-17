package handler

import (
	"errors"
	"net/http"

	"github.com/cto/ai-taskmanager/internal/domain"
	"github.com/cto/ai-taskmanager/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type LLMHandler struct {
	taskSvc *service.TaskService
	llmSvc  *service.LLMService
}

func NewLLMHandler(taskSvc *service.TaskService, llmSvc *service.LLMService) *LLMHandler {
	return &LLMHandler{taskSvc: taskSvc, llmSvc: llmSvc}
}

func (h *LLMHandler) resolveTask(w http.ResponseWriter, r *http.Request) (*domain.Task, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid task id", "INVALID_ID")
		return nil, false
	}
	task, err := h.taskSvc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			writeError(w, http.StatusNotFound, "task not found", "NOT_FOUND")
			return nil, false
		}
		writeError(w, http.StatusInternalServerError, "failed to get task")
		return nil, false
	}
	return task, true
}

// POST /api/v1/tasks/{id}/llm/categorize
func (h *LLMHandler) Categorize(w http.ResponseWriter, r *http.Request) {
	task, ok := h.resolveTask(w, r)
	if !ok {
		return
	}
	result, err := h.llmSvc.SuggestCategory(r.Context(), task)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "LLM error: "+err.Error(), "LLM_ERROR")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// POST /api/v1/tasks/{id}/llm/decompose
func (h *LLMHandler) Decompose(w http.ResponseWriter, r *http.Request) {
	task, ok := h.resolveTask(w, r)
	if !ok {
		return
	}
	result, err := h.llmSvc.DecomposeTask(r.Context(), task)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "LLM error: "+err.Error(), "LLM_ERROR")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// POST /api/v1/tasks/{id}/llm/suggest-priority
func (h *LLMHandler) SuggestPriority(w http.ResponseWriter, r *http.Request) {
	task, ok := h.resolveTask(w, r)
	if !ok {
		return
	}
	result, err := h.llmSvc.SuggestPriority(r.Context(), task)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "LLM error: "+err.Error(), "LLM_ERROR")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// GET /api/v1/llm/summary  (SSE streaming)
func (h *LLMHandler) Summary(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming not supported")
		return
	}

	filter := domain.TaskFilter{}
	if role := RoleFromCtx(r.Context()); role == domain.RoleUser {
		userID := UserIDFromCtx(r.Context())
		if userID != "" {
			filter.UserID = &userID
		}
	}
	tasks, err := h.taskSvc.List(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load tasks")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	if err := h.llmSvc.StreamWorkloadSummary(r.Context(), tasks, w, flusher); err != nil {
		_ = err // headers already sent
	}
}
