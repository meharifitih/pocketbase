package models

import (
	"time"

	"github.com/google/uuid"
)

type MilestoneStatus string

const (
	MilestoneStatusPending   MilestoneStatus = "pending"
	MilestoneStatusInProgress MilestoneStatus = "in_progress"
	MilestoneStatusCompleted MilestoneStatus = "completed"
	MilestoneStatusRejected  MilestoneStatus = "rejected"
)

type Milestone struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	ProjectID   uuid.UUID       `json:"project_id" db:"project_id"`
	Title       string          `json:"title" db:"title"`
	Description string          `json:"description" db:"description"`
	Amount      *float64        `json:"amount,omitempty" db:"amount"`
	Currency    string          `json:"currency" db:"currency"`
	DueDate     *time.Time      `json:"due_date,omitempty" db:"due_date"`
	Status      MilestoneStatus `json:"status" db:"status"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
	DeletedAt   *time.Time      `json:"deleted_at,omitempty" db:"deleted_at"` // Soft delete
}

func (m *Milestone) IsDeleted() bool {
	return m.DeletedAt != nil
}
