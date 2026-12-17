package message

import (
	"time"

	"github.com/google/uuid"
)

const File MessageType = "File"

type FileAttachment struct {
	ResourceID string `json:"resource_id"`
	Name       string `json:"name,omitempty"`
	MimeType   string `json:"mime_type,omitempty"`
	Kind       string `json:"kind,omitempty"`
}

type FileMessage struct {
	ID          string           `json:"id"`
	InvokeID    string           `json:"invoke_id"`
	CreatedAt   time.Time        `json:"created_at"`
	Type        MessageType      `json:"type" go2ts:"value='File'"`
	Content     string           `json:"content"`
	Role        Role             `json:"role"`
	Attachments []FileAttachment `json:"attachments,omitempty"`
}

func (f *FileMessage) GetID() string {
	return f.ID
}

func (f *FileMessage) GetCreatedAt() time.Time {
	return f.CreatedAt
}

func (f *FileMessage) GetInvokeID() string {
	return f.InvokeID
}

func (f *FileMessage) GetType() MessageType {
	return f.Type
}

func (f *FileMessage) SetInvokeID(id string) {
	f.InvokeID = id
}

func NewFileMessage(content string, role Role, attachments []FileAttachment) *FileMessage {
	return &FileMessage{
		ID:          uuid.New().String(),
		InvokeID:    "",
		CreatedAt:   time.Now(),
		Type:        File,
		Content:     content,
		Role:        role,
		Attachments: attachments,
	}
}
