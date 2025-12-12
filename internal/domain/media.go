package domain

import "mime/multipart"

const (
	MediaTypeImage = "image"
)

// MediaUploadItem carries a single media upload entry.
type MediaUploadItem struct {
	Type              string
	Label             string
	Order             *int
	SimpleAttributeID *int64
	FileHeader        *multipart.FileHeader
	ExtraTags         map[string]string // Campos adicionais que serão adicionados como tags
}

// MediaUpdateItem updates metadata of an existing media.
type MediaUpdateItem struct {
	ID                int64   `json:"id"`
	Label             *string `json:"label,omitempty"`
	Order             *int    `json:"ordem,omitempty"`
	SimpleAttributeID *int64  `json:"idAtributoSimples,omitempty"`
}

// MediaUploadResult returns the stored media information.
type MediaUploadResult struct {
	Metadata *MediaMetadata `json:"metadata,omitempty"`
}
