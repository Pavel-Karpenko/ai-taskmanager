import type {
  Task,
  TaskFilter,
  TaskListResponse,
  CreateTaskInput,
  UpdateTaskInput,
  CategorySuggestion,
  DecomposeSuggestion,
  PrioritySuggestion,
  User,
  AuthResponse,
  LoginInput,
  RegisterInput,
} from "./types";

const BASE = "/api/v1";

function getToken(): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem("auth_token");
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const token = getToken();
  const headers: Record<string, string> = { "Content-Type": "application/json" };
  if (token) headers["Authorization"] = `Bearer ${token}`;

  const res = await fetch(`${BASE}${path}`, {
    headers: { ...headers, ...(init?.headers as Record<string, string>) },
    ...init,
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(body.error ?? res.statusText);
  }
  if (res.status === 204) return undefined as T;
  return res.json();
}

// --- Tasks ---

export function buildQuery(filter: TaskFilter): string {
  const p = new URLSearchParams();
  if (filter.status) p.set("status", filter.status);
  if (filter.priority) p.set("priority", filter.priority);
  if (filter.due_before) p.set("due_before", filter.due_before);
  if (filter.q) p.set("q", filter.q);
  const s = p.toString();
  return s ? `?${s}` : "";
}

export const api = {
  tasks: {
    list: (filter: TaskFilter = {}) =>
      request<TaskListResponse>(`/tasks${buildQuery(filter)}`),

    get: (id: string) => request<Task>(`/tasks/${id}/`),

    create: (input: CreateTaskInput) =>
      request<Task>("/tasks/", { method: "POST", body: JSON.stringify(input) }),

    update: (id: string, input: UpdateTaskInput) =>
      request<Task>(`/tasks/${id}/`, {
        method: "PATCH",
        body: JSON.stringify(input),
      }),

    delete: (id: string) =>
      request<void>(`/tasks/${id}/`, { method: "DELETE" }),
  },

  llm: {
    categorize: (taskId: string) =>
      request<CategorySuggestion>(`/tasks/${taskId}/llm/categorize`, {
        method: "POST",
      }),

    decompose: (taskId: string) =>
      request<DecomposeSuggestion>(`/tasks/${taskId}/llm/decompose`, {
        method: "POST",
      }),

    suggestPriority: (taskId: string) =>
      request<PrioritySuggestion>(`/tasks/${taskId}/llm/suggest-priority`, {
        method: "POST",
      }),

    /** Returns an EventSource for streaming SSE summary. Token passed as query param since EventSource can't set headers. */
    summaryStream: (token?: string | null) => {
      const url = token
        ? `${BASE}/llm/summary?token=${encodeURIComponent(token)}`
        : `${BASE}/llm/summary`;
      return new EventSource(url);
    },
  },

  auth: {
    status: () => request<{ initialized: boolean }>("/auth/status"),
    setup: (input: RegisterInput) =>
      request<AuthResponse>("/auth/setup", {
        method: "POST",
        body: JSON.stringify(input),
      }),
    login: (input: LoginInput) =>
      request<AuthResponse>("/auth/login", {
        method: "POST",
        body: JSON.stringify(input),
      }),
    register: (input: RegisterInput) =>
      request<AuthResponse>("/auth/register", {
        method: "POST",
        body: JSON.stringify(input),
      }),
    me: () => request<User>("/auth/me"),
  },
};
