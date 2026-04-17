package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/cto/ai-taskmanager/internal/domain"
)

type LLMService struct {
	baseURL string
	model   string
	client  *http.Client
}

func NewLLMService(ollamaURL, model string) *LLMService {
	return &LLMService{
		baseURL: strings.TrimRight(ollamaURL, "/"),
		model:   model,
		client:  &http.Client{Timeout: 60 * time.Second},
	}
}

// --- Ollama API types ---

type ollamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ollamaChatRequest struct {
	Model    string          `json:"model"`
	Messages []ollamaMessage `json:"messages"`
	Stream   bool            `json:"stream"`
	Format   string          `json:"format,omitempty"`
}

type ollamaChatResponse struct {
	Message ollamaMessage `json:"message"`
	Done    bool          `json:"done"`
	Error   string        `json:"error,omitempty"`
}

// --- internal helpers ---

func (s *LLMService) chat(ctx context.Context, system, user string, jsonFormat bool) (string, error) {
	req := ollamaChatRequest{
		Model: s.model,
		Messages: []ollamaMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		Stream: false,
	}
	if jsonFormat {
		req.Format = "json"
	}

	body, err := json.Marshal(req)
	if err != nil {
		return "", err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("ollama unavailable: %w", err)
	}
	defer resp.Body.Close()

	var result ollamaChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if result.Error != "" {
		return "", fmt.Errorf("ollama error: %s", result.Error)
	}
	return result.Message.Content, nil
}

func (s *LLMService) chatStream(ctx context.Context, system, user string, w io.Writer, flusher http.Flusher) error {
	req := ollamaChatRequest{
		Model: s.model,
		Messages: []ollamaMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		Stream: true,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("ollama unavailable: %w", err)
	}
	defer resp.Body.Close()

	decoder := json.NewDecoder(resp.Body)
	for {
		var chunk ollamaChatResponse
		if err := decoder.Decode(&chunk); err != nil {
			if err == io.EOF {
				break
			}
			return err
		}
		if chunk.Error != "" {
			return fmt.Errorf("ollama: %s", chunk.Error)
		}
		if chunk.Message.Content != "" {
			escaped, _ := json.Marshal(chunk.Message.Content)
			fmt.Fprintf(w, "data: %s\n\n", escaped)
			flusher.Flush()
		}
		if chunk.Done {
			break
		}
	}
	fmt.Fprintf(w, "data: [DONE]\n\n")
	flusher.Flush()
	return nil
}

// --- LLM features ---

func (s *LLMService) SuggestCategory(ctx context.Context, task *domain.Task) (*domain.CategorySuggestion, error) {
	system := `You are a task categorization assistant. Given a task title and description, suggest a concise category or tag (1-3 words). Respond ONLY with valid JSON in this exact format: {"category": "string", "reasoning": "string"}`
	user := fmt.Sprintf("Task: %s\nDescription: %s", task.Title, task.Description)

	raw, err := s.chat(ctx, system, user, true)
	if err != nil {
		return nil, err
	}

	var result domain.CategorySuggestion
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		// Try to extract from raw text
		result.Category = extractField(raw, "category")
		result.Reasoning = extractField(raw, "reasoning")
		if result.Category == "" {
			return nil, fmt.Errorf("failed to parse LLM response: %s", raw)
		}
	}
	return &result, nil
}

func (s *LLMService) DecomposeTask(ctx context.Context, task *domain.Task) (*domain.DecomposeSuggestion, error) {
	system := `You are a productivity assistant. Break down a complex task into 3-6 smaller, actionable subtasks.
Respond ONLY with valid JSON. The subtasks field MUST be an array of plain strings, not objects.
Exact format: {"subtasks": ["do step one", "do step two", "do step three"], "reasoning": "string"}`
	user := fmt.Sprintf("Break down this task:\nTitle: %s\nDescription: %s", task.Title, task.Description)

	raw, err := s.chat(ctx, system, user, true)
	if err != nil {
		return nil, err
	}

	var result domain.DecomposeSuggestion
	if err := json.Unmarshal([]byte(raw), &result); err != nil || len(result.Subtasks) == 0 {
		// Fallback: LLM may return subtasks as array of objects like {"task":"...", "reasoning":"..."}
		var fallback struct {
			Subtasks []struct {
				Task        string `json:"task"`
				Title       string `json:"title"`
				Description string `json:"description"`
			} `json:"subtasks"`
			Reasoning string `json:"reasoning"`
		}
		if json.Unmarshal([]byte(raw), &fallback) == nil && len(fallback.Subtasks) > 0 {
			result.Reasoning = fallback.Reasoning
			for _, s := range fallback.Subtasks {
				text := s.Task
				if text == "" {
					text = s.Title
				}
				if text == "" {
					text = s.Description
				}
				if text != "" {
					result.Subtasks = append(result.Subtasks, text)
				}
			}
		}
	}
	if len(result.Subtasks) == 0 {
		return nil, fmt.Errorf("failed to parse LLM response: %s", raw)
	}
	return &result, nil
}

func (s *LLMService) SuggestPriority(ctx context.Context, task *domain.Task) (*domain.PrioritySuggestion, error) {
	dueInfo := "no due date"
	if task.DueDate != nil {
		daysUntil := int(time.Until(*task.DueDate).Hours() / 24)
		if daysUntil < 0 {
			dueInfo = fmt.Sprintf("overdue by %d days", -daysUntil)
		} else {
			dueInfo = fmt.Sprintf("due in %d days", daysUntil)
		}
	}

	system := `You are a task prioritization assistant. Suggest a priority level based on the task details. Respond ONLY with valid JSON in this exact format: {"priority": "low|medium|high", "reasoning": "string"}`
	user := fmt.Sprintf("Task: %s\nDescription: %s\nDue date: %s", task.Title, task.Description, dueInfo)

	raw, err := s.chat(ctx, system, user, true)
	if err != nil {
		return nil, err
	}

	var result domain.PrioritySuggestion
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return nil, fmt.Errorf("failed to parse LLM response: %s", raw)
	}
	if result.Priority != domain.PriorityLow && result.Priority != domain.PriorityMedium && result.Priority != domain.PriorityHigh {
		result.Priority = domain.PriorityMedium
	}
	return &result, nil
}

func (s *LLMService) StreamWorkloadSummary(ctx context.Context, tasks []*domain.Task, w io.Writer, flusher http.Flusher) error {
	now := time.Now()
	var taskLines []string
	overdue := 0
	for _, t := range tasks {
		line := fmt.Sprintf("- [%s] [%s] %s", t.Status, t.Priority, t.Title)
		if t.DueDate != nil {
			if t.DueDate.Before(now) && t.Status != domain.StatusDone {
				line += fmt.Sprintf(" (OVERDUE since %s)", t.DueDate.Format("2006-01-02"))
				overdue++
			} else {
				line += fmt.Sprintf(" (due %s)", t.DueDate.Format("2006-01-02"))
			}
		}
		taskLines = append(taskLines, line)
	}

	system := "You are a productivity assistant. Analyze the user's task list and provide a brief, friendly summary covering: overdue tasks, upcoming deadlines, and overall workload. Be concise (3-5 sentences)."
	user := fmt.Sprintf("Today is %s. Here are my tasks (%d total, %d overdue):\n%s",
		now.Format("2006-01-02"), len(tasks), overdue, strings.Join(taskLines, "\n"))

	return s.chatStream(ctx, system, user, w, flusher)
}

// extractField is a fallback for simple key extraction from malformed JSON
func extractField(s, key string) string {
	marker := fmt.Sprintf(`"%s"`, key)
	idx := strings.Index(s, marker)
	if idx < 0 {
		return ""
	}
	rest := s[idx+len(marker):]
	colon := strings.Index(rest, ":")
	if colon < 0 {
		return ""
	}
	rest = strings.TrimSpace(rest[colon+1:])
	if len(rest) == 0 {
		return ""
	}
	if rest[0] == '"' {
		end := strings.Index(rest[1:], `"`)
		if end >= 0 {
			return rest[1 : end+1]
		}
	}
	return ""
}
