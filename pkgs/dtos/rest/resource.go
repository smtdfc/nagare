package rest

import "time"

type ResourceKind string

const (
	ResourceImage ResourceKind = "image"
	ResourceAudio ResourceKind = "audio"
	ResourceVideo ResourceKind = "video"
	ResourceFile  ResourceKind = "file"
)

// Upload a resource
const (
	UploadResourceEndpoint = "/api/v1/resources"
	UploadResourceMethod   = POST
)

type UploadResourceResponse struct {
	Resource *Resource `json:"resource"`
}

type Resource struct {
	ID           string       `json:"id"`
	Kind         ResourceKind `json:"kind"`
	Origin       string       `json:"origin"`
	OriginalName string       `json:"original_name,omitempty"`
	MimeType     string       `json:"mime_type,omitempty"`
	SizeBytes    int64        `json:"size_bytes"`
	Width        int          `json:"width,omitempty"`
	Height       int          `json:"height,omitempty"`
	URL          string       `json:"url"`
	CreatedAt    time.Time    `json:"created_at"`
}

// Get resource metadata.
const (
	GetResourceEndpoint = "/api/v1/resources/:id"
	GetResourceMethod   = GET
)

type GetResourceResponse struct {
	Resource *Resource `json:"resource"`
}

// Get raw resource content.
const (
	GetResourceContentEndpoint = "/api/v1/resources/:id/content"
	GetResourceContentMethod   = GET
)

// Delete a resource.
const (
	DeleteResourceEndpoint = "/api/v1/resources/:id"
	DeleteResourceMethod   = DELETE
)

type DeleteResourceResponse struct{}
