import { api, buildQuery } from "../api";
import type { Task, User, AuthResponse } from "../types";

// ── helpers ──────────────────────────────────────────────────────────────────

const mockTask: Task = {
  id: "550e8400-e29b-41d4-a716-446655440000",
  title: "Test task",
  description: "A description",
  priority: "medium",
  status: "pending",
  created_at: "2024-01-01T00:00:00Z",
  updated_at: "2024-01-01T00:00:00Z",
};

function mockFetch(data: unknown, status = 200) {
  global.fetch = jest.fn().mockResolvedValue({
    ok: status >= 200 && status < 300,
    status,
    json: () => Promise.resolve(data),
    statusText: status === 200 ? "OK" : "Error",
  } as unknown as Response);
}

afterEach(() => jest.restoreAllMocks());

// ── buildQuery ────────────────────────────────────────────────────────────────

describe("buildQuery", () => {
  it("returns empty string for empty filter", () => {
    expect(buildQuery({})).toBe("");
  });

  it("encodes status filter", () => {
    expect(buildQuery({ status: "done" })).toBe("?status=done");
  });

  it("encodes multiple filters", () => {
    const q = buildQuery({ status: "pending", priority: "high", q: "test" });
    expect(q).toContain("status=pending");
    expect(q).toContain("priority=high");
    expect(q).toContain("q=test");
  });

  it("omits empty string values", () => {
    expect(buildQuery({ status: "" })).toBe("");
  });
});

// ── api.tasks.list ────────────────────────────────────────────────────────────

describe("api.tasks.list", () => {
  it("calls GET /api/v1/tasks/", async () => {
    mockFetch({ tasks: [mockTask], total: 1 });
    const result = await api.tasks.list();
    expect(result.tasks).toHaveLength(1);
    expect(result.total).toBe(1);
    expect(global.fetch).toHaveBeenCalledWith(
      expect.stringContaining("/api/v1/tasks"),
      expect.any(Object)
    );
  });

  it("appends filter query params", async () => {
    mockFetch({ tasks: [], total: 0 });
    await api.tasks.list({ status: "done", q: "work" });
    const url = (global.fetch as jest.Mock).mock.calls[0][0] as string;
    expect(url).toContain("status=done");
    expect(url).toContain("q=work");
  });

  it("throws on non-OK response", async () => {
    mockFetch({ error: "server error" }, 500);
    await expect(api.tasks.list()).rejects.toThrow("server error");
  });
});

// ── api.tasks.create ──────────────────────────────────────────────────────────

describe("api.tasks.create", () => {
  it("calls POST /api/v1/tasks/ and returns task", async () => {
    mockFetch(mockTask, 201);
    const result = await api.tasks.create({
      title: "Test task",
      priority: "medium",
      status: "pending",
    });
    expect(result.id).toBe(mockTask.id);
    const [, init] = (global.fetch as jest.Mock).mock.calls[0];
    expect(init.method).toBe("POST");
    const body = JSON.parse(init.body as string);
    expect(body.title).toBe("Test task");
  });

  it("throws when server returns error", async () => {
    mockFetch({ error: "title is required", code: "TITLE_REQUIRED" }, 400);
    await expect(
      api.tasks.create({ title: "", priority: "low", status: "pending" })
    ).rejects.toThrow("title is required");
  });
});

// ── api.tasks.update ──────────────────────────────────────────────────────────

describe("api.tasks.update", () => {
  it("calls PATCH /api/v1/tasks/:id/", async () => {
    const updated = { ...mockTask, title: "Updated" };
    mockFetch(updated);
    const result = await api.tasks.update(mockTask.id, { title: "Updated" });
    expect(result.title).toBe("Updated");
    const [url, init] = (global.fetch as jest.Mock).mock.calls[0];
    expect(url).toContain(mockTask.id);
    expect(init.method).toBe("PATCH");
  });
});

// ── api.tasks.delete ──────────────────────────────────────────────────────────

describe("api.tasks.delete", () => {
  it("calls DELETE /api/v1/tasks/:id/ and returns undefined", async () => {
    global.fetch = jest.fn().mockResolvedValue({
      ok: true,
      status: 204,
      json: () => Promise.resolve(undefined),
    } as unknown as Response);
    const result = await api.tasks.delete(mockTask.id);
    expect(result).toBeUndefined();
    const [url, init] = (global.fetch as jest.Mock).mock.calls[0];
    expect(url).toContain(mockTask.id);
    expect(init.method).toBe("DELETE");
  });

  it("throws on 404", async () => {
    mockFetch({ error: "task not found" }, 404);
    await expect(api.tasks.delete("non-existent-id")).rejects.toThrow(
      "task not found"
    );
  });
});

// ── api.llm.categorize ───────────────────────────────────────────────────────

describe("api.llm.categorize", () => {
  it("calls POST /api/v1/tasks/:id/llm/categorize", async () => {
    mockFetch({ category: "Work", reasoning: "it's work related" });
    const result = await api.llm.categorize(mockTask.id);
    expect(result.category).toBe("Work");
    const [url, init] = (global.fetch as jest.Mock).mock.calls[0];
    expect(url).toContain("llm/categorize");
    expect(init.method).toBe("POST");
  });
});

// ── api.llm.summaryStream ────────────────────────────────────────────────────

describe("api.llm.summaryStream", () => {
  it("returns an EventSource pointing at /api/v1/llm/summary", () => {
    const es = api.llm.summaryStream();
    expect(es.url).toContain("/api/v1/llm/summary");
    es.close();
  });

  it("appends token as query param when provided", () => {
    const es = api.llm.summaryStream("my-jwt-token");
    expect(es.url).toContain("token=my-jwt-token");
    es.close();
  });

  it("does not include token param when undefined", () => {
    const es = api.llm.summaryStream();
    expect(es.url).not.toContain("token=");
    es.close();
  });
});

// ── api.auth.status ───────────────────────────────────────────────────────────

const mockUser: User = {
  id: "user-1",
  username: "alice",
  email: "alice@test.com",
  role: "user",
};

const mockAuthResponse: AuthResponse = {
  token: "jwt-token-here",
  user: mockUser,
};

describe("api.auth.status", () => {
  it("calls GET /api/v1/auth/status and returns initialized flag", async () => {
    mockFetch({ initialized: false });
    const result = await api.auth.status();
    expect(result.initialized).toBe(false);
    expect(global.fetch).toHaveBeenCalledWith(
      expect.stringContaining("/api/v1/auth/status"),
      expect.any(Object)
    );
  });

  it("returns true when system is initialized", async () => {
    mockFetch({ initialized: true });
    const result = await api.auth.status();
    expect(result.initialized).toBe(true);
  });
});

// ── api.auth.setup ────────────────────────────────────────────────────────────

describe("api.auth.setup", () => {
  it("calls POST /api/v1/auth/setup and returns AuthResponse", async () => {
    mockFetch(mockAuthResponse, 201);
    const result = await api.auth.setup({
      username: "admin",
      email: "admin@test.com",
      password: "secret123",
    });
    expect(result.token).toBe("jwt-token-here");
    expect(result.user.role).toBe("user");
    const [url, init] = (global.fetch as jest.Mock).mock.calls[0];
    expect(url).toContain("/api/v1/auth/setup");
    expect(init.method).toBe("POST");
    const body = JSON.parse(init.body as string);
    expect(body.username).toBe("admin");
  });

  it("throws on conflict (already initialized)", async () => {
    mockFetch({ error: "superadmin already exists" }, 409);
    await expect(
      api.auth.setup({ username: "a", email: "a@a.com", password: "123456" })
    ).rejects.toThrow("superadmin already exists");
  });
});

// ── api.auth.login ────────────────────────────────────────────────────────────

describe("api.auth.login", () => {
  it("calls POST /api/v1/auth/login and returns AuthResponse", async () => {
    mockFetch(mockAuthResponse);
    const result = await api.auth.login({
      email: "alice@test.com",
      password: "secret123",
    });
    expect(result.token).toBe("jwt-token-here");
    expect(result.user.username).toBe("alice");
    const [url, init] = (global.fetch as jest.Mock).mock.calls[0];
    expect(url).toContain("/api/v1/auth/login");
    expect(init.method).toBe("POST");
  });

  it("throws on invalid credentials", async () => {
    mockFetch({ error: "invalid email or password" }, 401);
    await expect(
      api.auth.login({ email: "x@x.com", password: "wrong" })
    ).rejects.toThrow("invalid email or password");
  });
});

// ── api.auth.register ─────────────────────────────────────────────────────────

describe("api.auth.register", () => {
  it("calls POST /api/v1/auth/register and returns AuthResponse", async () => {
    mockFetch(mockAuthResponse, 201);
    const result = await api.auth.register({
      username: "alice",
      email: "alice@test.com",
      password: "secret123",
    });
    expect(result.user.username).toBe("alice");
    const [url, init] = (global.fetch as jest.Mock).mock.calls[0];
    expect(url).toContain("/api/v1/auth/register");
    expect(init.method).toBe("POST");
  });

  it("throws on duplicate email", async () => {
    mockFetch({ error: "email or username already taken" }, 409);
    await expect(
      api.auth.register({ username: "alice", email: "alice@test.com", password: "secret123" })
    ).rejects.toThrow("email or username already taken");
  });
});

// ── api.auth.me ───────────────────────────────────────────────────────────────

describe("api.auth.me", () => {
  it("calls GET /api/v1/auth/me and returns User", async () => {
    mockFetch(mockUser);
    const result = await api.auth.me();
    expect(result.username).toBe("alice");
    expect(result.role).toBe("user");
    const [url] = (global.fetch as jest.Mock).mock.calls[0];
    expect(url).toContain("/api/v1/auth/me");
  });

  it("includes Authorization header when token is in localStorage", async () => {
    localStorage.setItem("auth_token", "my-stored-token");
    mockFetch(mockUser);
    await api.auth.me();
    const [, init] = (global.fetch as jest.Mock).mock.calls[0];
    expect((init.headers as Record<string, string>)["Authorization"]).toBe(
      "Bearer my-stored-token"
    );
    localStorage.removeItem("auth_token");
  });

  it("throws 401 when not authenticated", async () => {
    mockFetch({ error: "unauthorized" }, 401);
    await expect(api.auth.me()).rejects.toThrow("unauthorized");
  });
});
