package http

import (
	"fmt"

	"github.com/gorilla/mux"

	"media-service/internal/config"
	"media-service/internal/http/handlers"
	"media-service/internal/http/middleware"
	"media-service/internal/services"
	"media-service/internal/storage"
)

func NewRouter(cfg *config.Config) (*mux.Router, error) {
	router := mux.NewRouter()

	// Initialize storage
	s3Storage, err := storage.NewS3Storage(cfg)
	if err != nil {
		return nil, fmt.Errorf("erro ao inicializar S3: %w", err)
	}
	mediaService := services.NewMediaService(s3Storage, cfg)

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler()
	statusHandler := handlers.NewStatusHandler(cfg)
	mediaHandler := handlers.NewMediaHandler(mediaService)

	// Apply global middleware
	router.Use(middleware.Logger)
	router.Use(middleware.Recovery)

	// Health check (no auth required)
	router.HandleFunc("/health", healthHandler.HealthCheck).Methods("GET")

	// Status endpoint (no auth required) - mostra configurações carregadas
	router.HandleFunc("/status", statusHandler.Status).Methods("GET")

	// API routes (with auth and tenant validation)
	api := router.PathPrefix("/api/v1").Subrouter()
	api.Use(middleware.AuthMiddleware(cfg))

	// Rotas genéricas para mídia de qualquer entidade
	api.HandleFunc("/media/{entity}/{entityId}", mediaHandler.Get).Methods("GET")
	api.HandleFunc("/media/{entity}/{entityId}", mediaHandler.Upload).Methods("POST") // Substitui todas as imagens
	api.HandleFunc("/media/{entity}/{entityId}", mediaHandler.Upsert).Methods("PUT")  // Adiciona ou substitui arquivo(s)
	api.HandleFunc("/media/{entity}/{entityId}", mediaHandler.Patch).Methods("PATCH") // Mesmo que PUT
	api.HandleFunc("/media/{entity}/{entityId}/metadata", mediaHandler.GetMetadata).Methods("GET")
	api.HandleFunc("/media/{entity}/{entityId}", mediaHandler.Delete).Methods("DELETE")

	return router, nil
}

// PrintStatus imprime o status formatado no console (usado no startup)
func PrintStatus(cfg *config.Config) {
	handlers.PrintStatus(cfg)
}
