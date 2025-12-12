package domain

// MediaMetadata representa o arquivo metadata.json
type MediaMetadata struct {
	TenantID string            `json:"tenantId"`
	Entity   string            `json:"entity"`
	EntityID string            `json:"entityId"`
	Tags     map[string]string `json:"tags"`
	Files    []FileMetadata    `json:"files"`
}

// FileMetadata representa informações de um arquivo gerado
type FileMetadata struct {
	URL                string `json:"url"`                          // URL relativa
	Width              int    `json:"width"`                        // Largura (0 se não for imagem ou original)
	Height             int    `json:"height"`                       // Altura (0 se não for imagem ou original)
	Format             string `json:"format"`                       // Formato do arquivo (webp, jpg, png, etc.)
	Size               int64  `json:"size"`                         // Tamanho do arquivo em bytes
	Transformation     bool   `json:"transformation"`               // true para variantes, false para original
	TransformationName string `json:"transformationName,omitempty"` // Nome da transformação (apenas para variantes)
	Filename           string `json:"filename"`                     // Nome do arquivo
	CreatedAt          string `json:"created_at"`                   // Timestamp de criação do arquivo
}
