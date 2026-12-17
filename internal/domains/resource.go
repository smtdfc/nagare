package domains

import "time"

const (
	ResourceKindImage = "image"
	ResourceKindAudio = "audio"
	ResourceKindVideo = "video"
	ResourceKindFile  = "file"
)

const (
	ResourceOriginUpload = "upload"
	ResourceOriginTool   = "tool"
	ResourceOriginPlugin = "plugin"
	ResourceOriginSystem = "system"
)

type Resource struct {
	ID           string
	Kind         string
	Origin       string
	StorageKey   string
	OriginalName string
	MimeType     string
	SizeBytes    int64
	SHA256       string
	Width        int
	Height       int
	Metadata     string
	CreatedAt    time.Time
	DeletedAt    *time.Time
}
