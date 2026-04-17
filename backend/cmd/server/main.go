package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cto/ai-taskmanager/internal/config"
	"github.com/cto/ai-taskmanager/internal/handler"
	"github.com/cto/ai-taskmanager/internal/migrations"
	"github.com/cto/ai-taskmanager/internal/repository/postgres"
	"github.com/cto/ai-taskmanager/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx := context.Background()

	// Run migrations via database/sql (goose requires database/sql)
	sqlDB, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("sql.Open: %v", err)
	}
	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("goose dialect: %v", err)
	}
	if err := goose.Up(sqlDB, "."); err != nil {
		log.Fatalf("migrations: %v", err)
	}
	sqlDB.Close()

	// pgxpool for application queries
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("pgxpool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("db ping: %v", err)
	}
	log.Println("database connected")

	// JWT secret
	jwtSecret := cfg.JWTSecret
	if jwtSecret == "" {
		log.Println("WARNING: JWT_SECRET not set, using random secret (tokens will be invalidated on restart)")
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			log.Fatalf("failed to generate JWT secret: %v", err)
		}
		jwtSecret = base64.StdEncoding.EncodeToString(b)
	}

	// Dependency injection
	taskRepo := postgres.NewTaskRepo(pool)
	userRepo := postgres.NewUserRepo(pool)

	taskSvc := service.NewTaskService(taskRepo)
	llmSvc := service.NewLLMService(cfg.OllamaURL, cfg.OllamaModel)
	authSvc := service.NewAuthService(userRepo, jwtSecret)

	// --reset-admin <new-password> CLI flag
	if len(os.Args) > 1 && os.Args[1] == "--reset-admin" {
		if len(os.Args) < 3 {
			log.Fatalf("usage: server --reset-admin <new-password>")
		}
		if err := authSvc.ResetSuperAdminPassword(ctx, os.Args[2]); err != nil {
			log.Fatalf("reset-admin: %v", err)
		}
		log.Println("superadmin password updated successfully")
		return
	}

	taskHandler := handler.NewTaskHandler(taskSvc)
	llmHandler := handler.NewLLMHandler(taskSvc, llmSvc)
	authHandler := handler.NewAuthHandler(authSvc)
	router := handler.NewRouter(taskHandler, llmHandler, authHandler, authSvc)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 120 * time.Second, // longer for LLM streaming
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("server listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")

	shutCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
	log.Println("server stopped")
}
