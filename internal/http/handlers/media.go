package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"

	"media-service/internal/domain"
	"media-service/internal/http/middleware"
	"media-service/internal/services"
)

type MediaHandler struct {
	service MediaService
}

type MediaService interface {
	ParseUploadRequest(r *http.Request, entity string) ([]domain.MediaUploadItem, error)
	ValidateEntity(entity string, entityIDStr string) (string, string, error)
	UploadMedia(ctx context.Context, input services.UploadMediaInput) ([]domain.MediaUploadResult, error)
	UpsertMedia(ctx context.Context, input services.UploadMediaInput) ([]domain.MediaUploadResult, error)
	UpdateMedia(ctx context.Context, input services.UpdateMediaInput) ([]domain.MediaUploadResult, error)
	DeleteMedia(ctx context.Context, tenantID string, entity string, entityID string) error
	GetMediaMetadata(ctx context.Context, tenantID string, entity string, entityID string) ([]*domain.MediaMetadata, error)
}

func NewMediaHandler(service MediaService) *MediaHandler {
	return &MediaHandler{
		service: service,
	}
}

// POST /media/{entity}/{entityId}
func (h *MediaHandler) Upload(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	entity, entityID, err := h.service.ValidateEntity(vars["entity"], vars["entityId"])
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("multipart inválido: %w", err))
		return
	}

	items, err := h.service.ParseUploadRequest(r, entity)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	tenantID := middleware.GetTenantIDFromContext(r.Context())
	result, err := h.service.UploadMedia(r.Context(), services.UploadMediaInput{
		TenantID: tenantID,
		Entity:   entity,
		EntityID: entityID,
		Items:    items,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	// Extrair apenas os metadados do resultado
	metadatas := make([]*domain.MediaMetadata, 0, len(result))
	for _, r := range result {
		if r.Metadata != nil {
			metadatas = append(metadatas, r.Metadata)
		}
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{"midia": metadatas})
}

// PUT /media/{entity}/{entityId} - Adiciona ou substitui arquivo(s) específico(s)
func (h *MediaHandler) Upsert(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	entity, entityID, err := h.service.ValidateEntity(vars["entity"], vars["entityId"])
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("multipart inválido: %w", err))
		return
	}

	items, err := h.service.ParseUploadRequest(r, entity)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	tenantID := middleware.GetTenantIDFromContext(r.Context())
	result, err := h.service.UpsertMedia(r.Context(), services.UploadMediaInput{
		TenantID: tenantID,
		Entity:   entity,
		EntityID: entityID,
		Items:    items,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	// Extrair apenas os metadados do resultado
	metadatas := make([]*domain.MediaMetadata, 0, len(result))
	for _, r := range result {
		if r.Metadata != nil {
			metadatas = append(metadatas, r.Metadata)
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"midia": metadatas})
}

// PATCH /media/{entity}/{entityId} - Mesmo comportamento do PUT
func (h *MediaHandler) Patch(w http.ResponseWriter, r *http.Request) {
	// PATCH faz a mesma coisa que PUT
	h.Upsert(w, r)
}

// Update updates metadata only (no file replacement) - mantido para compatibilidade
func (h *MediaHandler) Update(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	entity, entityID, err := h.service.ValidateEntity(vars["entity"], vars["entityId"])
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var payload struct {
		Midias []domain.MediaUpdateItem `json:"midias"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("json inválido: %w", err))
		return
	}

	tenantID := middleware.GetTenantIDFromContext(r.Context())
	result, err := h.service.UpdateMedia(r.Context(), services.UpdateMediaInput{
		TenantID: tenantID,
		Entity:   entity,
		EntityID: entityID,
		Items:    payload.Midias,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"midias": result})
}

// DELETE /media/{entity}/{entityId}
func (h *MediaHandler) Delete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	entity, entityID, err := h.service.ValidateEntity(vars["entity"], vars["entityId"])
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	tenantID := middleware.GetTenantIDFromContext(r.Context())
	if err := h.service.DeleteMedia(r.Context(), tenantID, entity, entityID); err != nil {
		if err == services.ErrMediaNotFound {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "mídia removida com sucesso"})
}

// GET /media/{entity}/{entityId}
func (h *MediaHandler) Get(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	entity, entityID, err := h.service.ValidateEntity(vars["entity"], vars["entityId"])
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	tenantID := middleware.GetTenantIDFromContext(r.Context())
	metadatas, err := h.service.GetMediaMetadata(r.Context(), tenantID, entity, entityID)
	if err != nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("metadata não encontrado: %w", err))
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"midia": metadatas})
}

// GET /media/{entity}/{entityId}/metadata
func (h *MediaHandler) GetMetadata(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	entity, entityID, err := h.service.ValidateEntity(vars["entity"], vars["entityId"])
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	tenantID := middleware.GetTenantIDFromContext(r.Context())
	metadatas, err := h.service.GetMediaMetadata(r.Context(), tenantID, entity, entityID)
	if err != nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("metadata não encontrado: %w", err))
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"midia": metadatas})
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
