import { render, screen, waitFor, act } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { AuthProvider, useAuth } from "../AuthProvider";
import { api } from "@/lib/api";
import type { User } from "@/lib/types";

jest.mock("@/lib/api", () => ({
  api: {
    auth: {
      me: jest.fn(),
    },
  },
}));

const mockMe = api.auth.me as jest.Mock;

const testUser: User = {
  id: "user-1",
  username: "testuser",
  email: "test@test.com",
  role: "user",
};

// Consumer component to expose context values in assertions
function Consumer() {
  const { user, token, isLoading } = useAuth();
  if (isLoading) return <div>loading</div>;
  return (
    <div>
      <span data-testid="user">{user ? user.username : "none"}</span>
      <span data-testid="token">{token ?? "none"}</span>
    </div>
  );
}

function LoginButton() {
  const { login } = useAuth();
  return (
    <button
      onClick={() => login("test-token", testUser)}
    >
      login
    </button>
  );
}

function LogoutButton() {
  const { logout } = useAuth();
  return <button onClick={logout}>logout</button>;
}

function wrap(children: React.ReactNode) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={qc}>
      <AuthProvider>{children}</AuthProvider>
    </QueryClientProvider>
  );
}

beforeEach(() => {
  localStorage.clear();
  jest.clearAllMocks();
});

// ── initial loading state ─────────────────────────────────────────────────────

test("resolves to no-user when localStorage is empty", async () => {
  wrap(<Consumer />);
  await waitFor(() =>
    expect(screen.getByTestId("user").textContent).toBe("none")
  );
  expect(screen.getByTestId("token").textContent).toBe("none");
});

// ── stored token validation ───────────────────────────────────────────────────

test("restores user from valid stored token on mount", async () => {
  localStorage.setItem("auth_token", "stored-token");
  mockMe.mockResolvedValue(testUser);

  wrap(<Consumer />);
  await waitFor(() =>
    expect(screen.getByTestId("user").textContent).toBe("testuser")
  );
  expect(screen.getByTestId("token").textContent).toBe("stored-token");
  expect(mockMe).toHaveBeenCalledTimes(1);
});

test("clears invalid stored token and resolves to no-user", async () => {
  localStorage.setItem("auth_token", "bad-token");
  mockMe.mockRejectedValue(new Error("Unauthorized"));

  wrap(<Consumer />);
  await waitFor(() =>
    expect(screen.getByTestId("user").textContent).toBe("none")
  );
  expect(localStorage.getItem("auth_token")).toBeNull();
});

// ── login ─────────────────────────────────────────────────────────────────────

test("login() stores token in localStorage and updates context", async () => {
  mockMe.mockRejectedValue(new Error("no token")); // no stored token
  wrap(
    <>
      <Consumer />
      <LoginButton />
    </>
  );
  await waitFor(() => expect(screen.getByTestId("user").textContent).toBe("none"));

  await act(async () => {
    await userEvent.click(screen.getByText("login"));
  });

  expect(screen.getByTestId("user").textContent).toBe("testuser");
  expect(screen.getByTestId("token").textContent).toBe("test-token");
  expect(localStorage.getItem("auth_token")).toBe("test-token");
});

// ── logout ────────────────────────────────────────────────────────────────────

test("logout() clears user and token from localStorage", async () => {
  localStorage.setItem("auth_token", "stored-token");
  mockMe.mockResolvedValue(testUser);

  wrap(
    <>
      <Consumer />
      <LogoutButton />
    </>
  );
  await waitFor(() =>
    expect(screen.getByTestId("user").textContent).toBe("testuser")
  );

  await act(async () => {
    await userEvent.click(screen.getByText("logout"));
  });

  expect(screen.getByTestId("user").textContent).toBe("none");
  expect(screen.getByTestId("token").textContent).toBe("none");
  expect(localStorage.getItem("auth_token")).toBeNull();
});

// ── useAuth outside provider ──────────────────────────────────────────────────

test("useAuth() throws when used outside AuthProvider", () => {
  const spy = jest.spyOn(console, "error").mockImplementation(() => {});
  function Bare() {
    useAuth();
    return null;
  }
  expect(() => render(<Bare />)).toThrow("useAuth must be used within AuthProvider");
  spy.mockRestore();
});
