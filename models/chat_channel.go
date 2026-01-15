package models

import (
	"time"

	"github.com/google/uuid"
)

// ChatChannel represents a GetStream chat channel linked to a project
type ChatChannel struct {
	ID        uuid.UUID `json:"id" db:"id"`
	ProjectID uuid.UUID `json:"project_id" db:"project_id"`
	ChannelID string    `json:"channel_id" db:"channel_id"` // GetStream channel ID
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"` // Soft delete
}

func (c *ChatChannel) IsDeleted() bool {
	return c.DeletedAt != nil
}
