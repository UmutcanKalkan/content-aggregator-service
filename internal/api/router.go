package api

import (
	"net/http"

	"content-aggregator-service/internal/api/handler"
	"content-aggregator-service/internal/api/middleware"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func NewRouter(contentHandler *handler.ContentHandler) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Recovery)
	r.Use(middleware.Logger)
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/health", contentHandler.HealthCheck)
	r.Get("/contents/search", contentHandler.SearchContents)
	r.Get("/contents/{id}", contentHandler.GetContent)
	r.Post("/sync", contentHandler.SyncProviders)
	r.Delete("/contents", contentHandler.ClearContents)

	return r
}
