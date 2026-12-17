package routes

import (
	"github.com/go-chi/chi/v5"

	"github.com/Bushendra/hyderabad-home-tuitions/internal/handlers"
)

func SetupRouter(authHandler *handlers.AuthHandler,) *chi.Mux {

	router := chi.NewRouter()

	router.Get("/health", handlers.HealthHandler)

    router.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/register", authHandler.Register)
	})

	return router
}