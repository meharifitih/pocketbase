package models

import (
	"time"

	"github.com/google/uuid"
)

type ProposalStatus string

const (
	ProposalStatusSent     ProposalStatus = "sent"
	ProposalStatusAccepted ProposalStatus = "accepted"
	ProposalStatusRejected ProposalStatus = "rejected"
	ProposalStatusWithdrawn ProposalStatus = "withdrawn"
)

type Proposal struct {
	ID          uuid.UUID     `json:"id" db:"id"`
	ProjectID   uuid.UUID     `json:"project_id" db:"project_id"`
	FreelancerID uuid.UUID    `json:"freelancer_id" db:"freelancer_id"`
	ClientID    uuid.UUID     `json:"client_id" db:"client_id"`
	Message     string        `json:"message" db:"message"`
	ProposedRate *float64     `json:"proposed_rate,omitempty" db:"proposed_rate"`
	Currency     string       `json:"currency" db:"currency"`
	EstimatedHours *int       `json:"estimated_hours,omitempty" db:"estimated_hours"`
	Status      ProposalStatus `json:"status" db:"status"`
	CreatedAt   time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at" db:"updated_at"`
	DeletedAt   *time.Time    `json:"deleted_at,omitempty" db:"deleted_at"` // Soft delete
}

func (p *Proposal) IsDeleted() bool {
	return p.DeletedAt != nil
}
