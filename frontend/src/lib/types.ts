export type Priority = "low" | "medium" | "high";
export type Status = "pending" | "in_progress" | "done";

export interface Task {
  id: string;
  title: string;
  description: string;
  priority: Priority;
  status: Status;
  due_date?: string | null;
  category?: string;
  created_at: string;
  updated_at: string;
}

export interface TaskFilter {
  status?: Status | "";
  priority?: Priority | "";
  due_before?: string;
  q?: string;
}

export interface CreateTaskInput {
  title: string;
  description?: string;
  priority: Priority;
  status: Status;
  due_date?: string | null;
  category?: string;
}

export interface UpdateTaskInput {
  title?: string;
  description?: string;
  priority?: Priority;
  status?: Status;
  due_date?: string | null;
  clear_due_date?: boolean;
  category?: string;
}

export interface TaskListResponse {
  tasks: Task[];
  total: number;
}

// LLM types
export interface CategorySuggestion {
  category: string;
  reasoning: string;
}

export interface DecomposeSuggestion {
  subtasks: string[];
  reasoning: string;
}

export interface PrioritySuggestion {
  priority: Priority;
  reasoning: string;
}

export interface ApiError {
  error: string;
  code?: string;
}

// Auth types
export type UserRole = "superadmin" | "user";

export interface User {
  id: string;
  username: string;
  email: string;
  role: UserRole;
}

export interface AuthResponse {
  token: string;
  user: User;
}

export interface LoginInput {
  email: string;
  password: string;
}

export interface RegisterInput {
  username: string;
  email: string;
  password: string;
}
