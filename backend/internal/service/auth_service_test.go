package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cto/ai-taskmanager/internal/domain"
	"github.com/cto/ai-taskmanager/internal/service"
	"github.com/cto/ai-taskmanager/internal/testutil"
)

const authTestSecret = "auth-test-secret"

func newAuth() (*service.AuthService, *testutil.MockUserRepo) {
	repo := testutil.NewMockUserRepo()
	return service.NewAuthService(repo, authTestSecret), repo
}

func validInput(username, email string) domain.RegisterInput {
	return domain.RegisterInput{Username: username, Email: email, Password: "password123"}
}

// ── IsInitialized ─────────────────────────────────────────────────────────────

func TestIsInitialized_NoUsers_ReturnsFalse(t *testing.T) {
	svc, _ := newAuth()
	ok, err := svc.IsInitialized(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Error("expected false, got true")
	}
}

func TestIsInitialized_WithSuperAdmin_ReturnsTrue(t *testing.T) {
	svc, repo := newAuth()
	repo.SeedUser(&domain.User{ID: "1", Email: "a@a.com", Username: "admin", Role: domain.RoleSuperAdmin})
	ok, err := svc.IsInitialized(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Error("expected true, got false")
	}
}

// ── SetupSuperAdmin ───────────────────────────────────────────────────────────

func TestSetupSuperAdmin_Success(t *testing.T) {
	svc, repo := newAuth()
	resp, err := svc.SetupSuperAdmin(context.Background(), validInput("admin", "admin@test.com"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Token == "" {
		t.Error("expected non-empty token")
	}
	if resp.User.Role != domain.RoleSuperAdmin {
		t.Errorf("role = %q, want superadmin", resp.User.Role)
	}
	if repo.Len() != 1 {
		t.Errorf("repo len = %d, want 1", repo.Len())
	}
}

func TestSetupSuperAdmin_AlreadyInitialized(t *testing.T) {
	svc, repo := newAuth()
	repo.SeedUser(&domain.User{ID: "1", Email: "a@a.com", Username: "admin", Role: domain.RoleSuperAdmin})
	_, err := svc.SetupSuperAdmin(context.Background(), validInput("admin2", "admin2@test.com"))
	if !errors.Is(err, service.ErrAlreadyInitialized) {
		t.Errorf("expected ErrAlreadyInitialized, got %v", err)
	}
}

func TestSetupSuperAdmin_EmptyUsername_ReturnsInvalidInput(t *testing.T) {
	svc, _ := newAuth()
	_, err := svc.SetupSuperAdmin(context.Background(), domain.RegisterInput{
		Username: "", Email: "admin@test.com", Password: "password123",
	})
	if !errors.Is(err, service.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func TestSetupSuperAdmin_ShortPassword_ReturnsInvalidInput(t *testing.T) {
	svc, _ := newAuth()
	_, err := svc.SetupSuperAdmin(context.Background(), domain.RegisterInput{
		Username: "admin", Email: "admin@test.com", Password: "abc",
	})
	if !errors.Is(err, service.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

// ── Register ──────────────────────────────────────────────────────────────────

func TestRegister_Success_RoleIsUser(t *testing.T) {
	svc, _ := newAuth()
	resp, err := svc.Register(context.Background(), validInput("alice", "alice@test.com"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.User.Role != domain.RoleUser {
		t.Errorf("role = %q, want user", resp.User.Role)
	}
	if resp.Token == "" {
		t.Error("expected non-empty token")
	}
}

func TestRegister_DuplicateEmail_ReturnsErrUserExists(t *testing.T) {
	svc, _ := newAuth()
	if _, err := svc.Register(context.Background(), validInput("alice", "alice@test.com")); err != nil {
		t.Fatalf("first register failed: %v", err)
	}
	_, err := svc.Register(context.Background(), validInput("alice2", "alice@test.com"))
	if !errors.Is(err, service.ErrUserExists) {
		t.Errorf("expected ErrUserExists, got %v", err)
	}
}

// ── Login ─────────────────────────────────────────────────────────────────────

func TestLogin_ValidCredentials_ReturnsToken(t *testing.T) {
	svc, _ := newAuth()
	if _, err := svc.Register(context.Background(), validInput("bob", "bob@test.com")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	resp, err := svc.Login(context.Background(), domain.LoginInput{
		Email: "bob@test.com", Password: "password123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Token == "" {
		t.Error("expected non-empty token")
	}
	if resp.User.Username != "bob" {
		t.Errorf("username = %q, want bob", resp.User.Username)
	}
}

func TestLogin_WrongPassword_ReturnsInvalidCredentials(t *testing.T) {
	svc, _ := newAuth()
	if _, err := svc.Register(context.Background(), validInput("bob", "bob@test.com")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	_, err := svc.Login(context.Background(), domain.LoginInput{
		Email: "bob@test.com", Password: "wrongpassword",
	})
	if !errors.Is(err, service.ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestLogin_UnknownEmail_ReturnsInvalidCredentials(t *testing.T) {
	svc, _ := newAuth()
	_, err := svc.Login(context.Background(), domain.LoginInput{
		Email: "nobody@test.com", Password: "password123",
	})
	if !errors.Is(err, service.ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestLogin_EmptyFields_ReturnsInvalidCredentials(t *testing.T) {
	svc, _ := newAuth()
	_, err := svc.Login(context.Background(), domain.LoginInput{})
	if !errors.Is(err, service.ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

// ── ParseToken ────────────────────────────────────────────────────────────────

func TestParseToken_ValidToken_ReturnsClaims(t *testing.T) {
	svc, _ := newAuth()
	resp, err := svc.Register(context.Background(), validInput("carol", "carol@test.com"))
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	claims, err := svc.ParseToken(resp.Token)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if claims.UserID == "" {
		t.Error("expected non-empty UserID in claims")
	}
	if claims.Role != domain.RoleUser {
		t.Errorf("role = %q, want user", claims.Role)
	}
}

func TestParseToken_InvalidToken_ReturnsError(t *testing.T) {
	svc, _ := newAuth()
	_, err := svc.ParseToken("not.a.valid.jwt")
	if err == nil {
		t.Error("expected error for invalid token, got nil")
	}
}

func TestParseToken_WrongSecret_ReturnsError(t *testing.T) {
	otherSvc := service.NewAuthService(testutil.NewMockUserRepo(), "other-secret")
	resp, err := otherSvc.Register(context.Background(), validInput("dave", "dave@test.com"))
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	// Parse token signed by other service with original svc (different secret)
	svc, _ := newAuth()
	_, err = svc.ParseToken(resp.Token)
	if err == nil {
		t.Error("expected error for token signed with wrong secret, got nil")
	}
}

// ── ResetSuperAdminPassword ───────────────────────────────────────────────────

func TestResetSuperAdminPassword_Success(t *testing.T) {
	svc, _ := newAuth()
	if _, err := svc.SetupSuperAdmin(context.Background(), validInput("admin", "admin@test.com")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := svc.ResetSuperAdminPassword(context.Background(), "newpassword123"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	// Should be able to login with new password
	resp, err := svc.Login(context.Background(), domain.LoginInput{
		Email: "admin@test.com", Password: "newpassword123",
	})
	if err != nil {
		t.Fatalf("login with new password: %v", err)
	}
	if resp.Token == "" {
		t.Error("expected token after password reset")
	}
}

func TestResetSuperAdminPassword_TooShort_ReturnsError(t *testing.T) {
	svc, _ := newAuth()
	if _, err := svc.SetupSuperAdmin(context.Background(), validInput("admin", "admin@test.com")); err != nil {
		t.Fatalf("setup: %v", err)
	}
	err := svc.ResetSuperAdminPassword(context.Background(), "abc")
	if err == nil {
		t.Error("expected error for short password, got nil")
	}
}

func TestResetSuperAdminPassword_NoSuperAdmin_ReturnsError(t *testing.T) {
	svc, _ := newAuth()
	err := svc.ResetSuperAdminPassword(context.Background(), "newpassword123")
	if err == nil {
		t.Error("expected error when no superadmin exists, got nil")
	}
}
