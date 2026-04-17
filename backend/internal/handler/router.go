package handler

import (
	"net/http"

	"github.com/cto/ai-taskmanager/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func NewRouter(tasks *TaskHandler, llm *LLMHandler, auth *AuthHandler, authSvc *service.AuthService) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:3001", "http://frontend:3000"},
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type", "Authorization"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Route("/api/v1", func(r chi.Router) {
		// Public auth routes
		r.Route("/auth", func(r chi.Router) {
			r.Get("/status", auth.Status)
			r.Post("/setup", auth.Setup)
			r.Post("/register", auth.Register)
			r.Post("/login", auth.Login)
			r.With(RequireAuth(authSvc)).Get("/me", auth.Me)
		})

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(RequireAuth(authSvc))

			r.Route("/tasks", func(r chi.Router) {
				r.Get("/", tasks.List)
				r.Post("/", tasks.Create)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", tasks.Get)
					r.Patch("/", tasks.Update)
					r.Delete("/", tasks.Delete)
					r.Post("/llm/categorize", llm.Categorize)
					r.Post("/llm/decompose", llm.Decompose)
					r.Post("/llm/suggest-priority", llm.SuggestPriority)
				})
			})

			r.Get("/llm/summary", llm.Summary)
		})
	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	return r
}
