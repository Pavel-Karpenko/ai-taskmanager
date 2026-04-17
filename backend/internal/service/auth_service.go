package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cto/ai-taskmanager/internal/domain"
	"github.com/cto/ai-taskmanager/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrAlreadyInitialized = errors.New("superadmin already exists")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserExists         = errors.New("email or username already taken")
)

type Claims struct {
	UserID string      `json:"user_id"`
	Role   domain.Role `json:"role"`
	jwt.RegisteredClaims
}

type AuthService struct {
	users  repository.UserRepository
	secret []byte
}

func NewAuthService(users repository.UserRepository, secret string) *AuthService {
	return &AuthService{users: users, secret: []byte(secret)}
}

func (s *AuthService) IsInitialized(ctx context.Context) (bool, error) {
	n, err := s.users.CountSuperAdmins(ctx)
	return n > 0, err
}

func (s *AuthService) SetupSuperAdmin(ctx context.Context, in domain.RegisterInput) (*domain.AuthResponse, error) {
	if err := validateRegisterInput(in); err != nil {
		return nil, err
	}
	initialized, err := s.IsInitialized(ctx)
	if err != nil {
		return nil, err
	}
	if initialized {
		return nil, ErrAlreadyInitialized
	}
	return s.createUser(ctx, in, domain.RoleSuperAdmin)
}

func (s *AuthService) Register(ctx context.Context, in domain.RegisterInput) (*domain.AuthResponse, error) {
	if err := validateRegisterInput(in); err != nil {
		return nil, err
	}
	return s.createUser(ctx, in, domain.RoleUser)
}

func (s *AuthService) Login(ctx context.Context, in domain.LoginInput) (*domain.AuthResponse, error) {
	if in.Email == "" || in.Password == "" {
		return nil, ErrInvalidCredentials
	}
	u, err := s.users.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(in.Email)))
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}
	token, err := s.signToken(u)
	if err != nil {
		return nil, err
	}
	return &domain.AuthResponse{Token: token, User: toPublic(u)}, nil
}

func (s *AuthService) ParseToken(tokenStr string) (*Claims, error) {
	t, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := t.Claims.(*Claims)
	if !ok || !t.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}

func (s *AuthService) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	return s.users.GetByID(ctx, id)
}

func (s *AuthService) ResetSuperAdminPassword(ctx context.Context, newPassword string) error {
	if len(newPassword) < 6 {
		return fmt.Errorf("password must be at least 6 characters")
	}
	admin, err := s.users.GetSuperAdmin(ctx)
	if err != nil {
		return err
	}
	if admin == nil {
		return fmt.Errorf("no superadmin found")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.users.ResetPassword(ctx, admin.ID, string(hash))
}

// --- helpers ---

func (s *AuthService) createUser(ctx context.Context, in domain.RegisterInput, role domain.Role) (*domain.AuthResponse, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := &domain.User{
		ID:           uuid.New().String(),
		Username:     strings.TrimSpace(in.Username),
		Email:        strings.ToLower(strings.TrimSpace(in.Email)),
		PasswordHash: string(hash),
		Role:         role,
		CreatedAt:    time.Now(),
	}
	if err := s.users.Create(ctx, u); err != nil {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			return nil, ErrUserExists
		}
		return nil, err
	}
	token, err := s.signToken(u)
	if err != nil {
		return nil, err
	}
	return &domain.AuthResponse{Token: token, User: toPublic(u)}, nil
}

func (s *AuthService) signToken(u *domain.User) (string, error) {
	claims := &Claims{
		UserID: u.ID,
		Role:   u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
}

func validateRegisterInput(in domain.RegisterInput) error {
	if strings.TrimSpace(in.Username) == "" {
		return fmt.Errorf("%w: username required", ErrInvalidInput)
	}
	if strings.TrimSpace(in.Email) == "" {
		return fmt.Errorf("%w: email required", ErrInvalidInput)
	}
	if len(in.Password) < 6 {
		return fmt.Errorf("%w: password must be at least 6 characters", ErrInvalidInput)
	}
	return nil
}

func toPublic(u *domain.User) domain.PublicUser {
	return domain.PublicUser{ID: u.ID, Username: u.Username, Email: u.Email, Role: u.Role}
}
