package repository

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/getstream/freelance-marketplace/models"
)

type ProposalRepository struct {
	db *sql.DB
}

func NewProposalRepository(db *sql.DB) *ProposalRepository {
	return &ProposalRepository{db: db}
}

func (r *ProposalRepository) Create(proposal *models.Proposal) error {
	query := `INSERT INTO proposals (id, project_id, freelancer_id, client_id, message, proposed_rate, currency, estimated_hours, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	
	now := time.Now()
	proposal.ID = uuid.New()
	proposal.CreatedAt = now
	proposal.UpdatedAt = now

	_, err := r.db.Exec(query, proposal.ID, proposal.ProjectID, proposal.FreelancerID, proposal.ClientID,
		proposal.Message, proposal.ProposedRate, proposal.Currency, proposal.EstimatedHours, proposal.Status,
		proposal.CreatedAt, proposal.UpdatedAt)
	return err
}

func (r *ProposalRepository) GetByID(id uuid.UUID) (*models.Proposal, error) {
	query := `SELECT id, project_id, freelancer_id, client_id, message, proposed_rate, currency, estimated_hours, status, created_at, updated_at, deleted_at
		FROM proposals WHERE id = $1 AND deleted_at IS NULL`
	
	proposal := &models.Proposal{}
	err := r.db.QueryRow(query, id).Scan(
		&proposal.ID, &proposal.ProjectID, &proposal.FreelancerID, &proposal.ClientID,
		&proposal.Message, &proposal.ProposedRate, &proposal.Currency, &proposal.EstimatedHours,
		&proposal.Status, &proposal.CreatedAt, &proposal.UpdatedAt, &proposal.DeletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return proposal, err
}

func (r *ProposalRepository) ListByProject(projectID uuid.UUID) ([]*models.Proposal, error) {
	query := `SELECT id, project_id, freelancer_id, client_id, message, proposed_rate, currency, estimated_hours, status, created_at, updated_at, deleted_at
		FROM proposals WHERE project_id = $1 AND deleted_at IS NULL ORDER BY created_at DESC`
	
	rows, err := r.db.Query(query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var proposals []*models.Proposal
	for rows.Next() {
		proposal := &models.Proposal{}
		err := rows.Scan(
			&proposal.ID, &proposal.ProjectID, &proposal.FreelancerID, &proposal.ClientID,
			&proposal.Message, &proposal.ProposedRate, &proposal.Currency, &proposal.EstimatedHours,
			&proposal.Status, &proposal.CreatedAt, &proposal.UpdatedAt, &proposal.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		proposals = append(proposals, proposal)
	}

	return proposals, rows.Err()
}

func (r *ProposalRepository) ListByFreelancer(freelancerID uuid.UUID) ([]*models.Proposal, error) {
	query := `SELECT id, project_id, freelancer_id, client_id, message, proposed_rate, currency, estimated_hours, status, created_at, updated_at, deleted_at
		FROM proposals WHERE freelancer_id = $1 AND deleted_at IS NULL ORDER BY created_at DESC`
	
	rows, err := r.db.Query(query, freelancerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var proposals []*models.Proposal
	for rows.Next() {
		proposal := &models.Proposal{}
		err := rows.Scan(
			&proposal.ID, &proposal.ProjectID, &proposal.FreelancerID, &proposal.ClientID,
			&proposal.Message, &proposal.ProposedRate, &proposal.Currency, &proposal.EstimatedHours,
			&proposal.Status, &proposal.CreatedAt, &proposal.UpdatedAt, &proposal.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		proposals = append(proposals, proposal)
	}

	return proposals, rows.Err()
}

func (r *ProposalRepository) Update(proposal *models.Proposal) error {
	query := `UPDATE proposals SET message = $1, proposed_rate = $2, currency = $3, estimated_hours = $4, status = $5, updated_at = $6
		WHERE id = $7 AND deleted_at IS NULL`
	
	proposal.UpdatedAt = time.Now()
	_, err := r.db.Exec(query, proposal.Message, proposal.ProposedRate, proposal.Currency,
		proposal.EstimatedHours, proposal.Status, proposal.UpdatedAt, proposal.ID)
	return err
}

func (r *ProposalRepository) Delete(id uuid.UUID) error {
	// Soft delete
	query := `UPDATE proposals SET deleted_at = $1 WHERE id = $2 AND deleted_at IS NULL`
	_, err := r.db.Exec(query, time.Now(), id)
	return err
}
