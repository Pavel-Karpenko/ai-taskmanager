import { render, screen, waitFor } from "@testing-library/react";
import { AuthGuard } from "../AuthGuard";
import { useAuth } from "@/providers/AuthProvider";
import { useRouter } from "next/navigation";
import { api } from "@/lib/api";
import type { User } from "@/lib/types";

jest.mock("next/navigation", () => ({
  useRouter: jest.fn(),
}));
jest.mock("@/providers/AuthProvider", () => ({
  useAuth: jest.fn(),
}));
jest.mock("@/lib/api", () => ({
  api: {
    auth: {
      status: jest.fn(),
    },
  },
}));

const mockReplace = jest.fn();
const mockUseAuth = useAuth as jest.Mock;
const mockStatus = api.auth.status as jest.Mock;

const testUser: User = {
  id: "1",
  username: "alice",
  email: "alice@test.com",
  role: "user",
};

beforeEach(() => {
  jest.clearAllMocks();
  (useRouter as jest.Mock).mockReturnValue({ replace: mockReplace });
});

// ── loading state ─────────────────────────────────────────────────────────────

test("renders spinner while isLoading is true", () => {
  mockUseAuth.mockReturnValue({ user: null, isLoading: true });
  render(<AuthGuard><div>protected</div></AuthGuard>);
  expect(screen.queryByText("protected")).not.toBeInTheDocument();
});

// ── authenticated ─────────────────────────────────────────────────────────────

test("renders children when user is authenticated", () => {
  mockUseAuth.mockReturnValue({ user: testUser, isLoading: false });
  render(<AuthGuard><div>protected content</div></AuthGuard>);
  expect(screen.getByText("protected content")).toBeInTheDocument();
  expect(mockReplace).not.toHaveBeenCalled();
});

// ── unauthenticated redirects ─────────────────────────────────────────────────

test("redirects to /login when not authenticated and system is initialized", async () => {
  mockUseAuth.mockReturnValue({ user: null, isLoading: false });
  mockStatus.mockResolvedValue({ initialized: true });

  render(<AuthGuard><div>protected</div></AuthGuard>);
  await waitFor(() => expect(mockReplace).toHaveBeenCalledWith("/login"));
  expect(screen.queryByText("protected")).not.toBeInTheDocument();
});

test("redirects to /setup when system is not initialized", async () => {
  mockUseAuth.mockReturnValue({ user: null, isLoading: false });
  mockStatus.mockResolvedValue({ initialized: false });

  render(<AuthGuard><div>protected</div></AuthGuard>);
  await waitFor(() => expect(mockReplace).toHaveBeenCalledWith("/setup"));
});

test("does not redirect while still loading", () => {
  mockUseAuth.mockReturnValue({ user: null, isLoading: true });
  render(<AuthGuard><div>protected</div></AuthGuard>);
  expect(mockReplace).not.toHaveBeenCalled();
  expect(mockStatus).not.toHaveBeenCalled();
});
