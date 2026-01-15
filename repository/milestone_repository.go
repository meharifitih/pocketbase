package repository

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/getstream/freelance-marketplace/models"
)

type MilestoneRepository struct {
	db *sql.DB
}

func NewMilestoneRepository(db *sql.DB) *MilestoneRepository {
	return &MilestoneRepository{db: db}
}

func (r *MilestoneRepository) Create(milestone *models.Milestone) error {
	query := `INSERT INTO milestones (id, project_id, title, description, amount, currency, due_date, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	
	now := time.Now()
	milestone.ID = uuid.New()
	milestone.CreatedAt = now
	milestone.UpdatedAt = now

	_, err := r.db.Exec(query, milestone.ID, milestone.ProjectID, milestone.Title, milestone.Description,
		milestone.Amount, milestone.Currency, milestone.DueDate, milestone.Status, milestone.CreatedAt, milestone.UpdatedAt)
	return err
}

func (r *MilestoneRepository) GetByID(id uuid.UUID) (*models.Milestone, error) {
	query := `SELECT id, project_id, title, description, amount, currency, due_date, status, created_at, updated_at, deleted_at
		FROM milestones WHERE id = $1 AND deleted_at IS NULL`
	
	milestone := &models.Milestone{}
	err := r.db.QueryRow(query, id).Scan(
		&milestone.ID, &milestone.ProjectID, &milestone.Title, &milestone.Description,
		&milestone.Amount, &milestone.Currency, &milestone.DueDate, &milestone.Status,
		&milestone.CreatedAt, &milestone.UpdatedAt, &milestone.DeletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return milestone, err
}

func (r *MilestoneRepository) ListByProject(projectID uuid.UUID) ([]*models.Milestone, error) {
	query := `SELECT id, project_id, title, description, amount, currency, due_date, status, created_at, updated_at, deleted_at
		FROM milestones WHERE project_id = $1 AND deleted_at IS NULL ORDER BY created_at ASC`
	
	rows, err := r.db.Query(query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var milestones []*models.Milestone
	for rows.Next() {
		milestone := &models.Milestone{}
		err := rows.Scan(
			&milestone.ID, &milestone.ProjectID, &milestone.Title, &milestone.Description,
			&milestone.Amount, &milestone.Currency, &milestone.DueDate, &milestone.Status,
			&milestone.CreatedAt, &milestone.UpdatedAt, &milestone.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		milestones = append(milestones, milestone)
	}

	return milestones, rows.Err()
}

func (r *MilestoneRepository) Update(milestone *models.Milestone) error {
	query := `UPDATE milestones SET title = $1, description = $2, amount = $3, currency = $4, due_date = $5, status = $6, updated_at = $7
		WHERE id = $8 AND deleted_at IS NULL`
	
	milestone.UpdatedAt = time.Now()
	_, err := r.db.Exec(query, milestone.Title, milestone.Description, milestone.Amount,
		milestone.Currency, milestone.DueDate, milestone.Status, milestone.UpdatedAt, milestone.ID)
	return err
}

func (r *MilestoneRepository) Delete(id uuid.UUID) error {
	// Soft delete
	query := `UPDATE milestones SET deleted_at = $1 WHERE id = $2 AND deleted_at IS NULL`
	_, err := r.db.Exec(query, time.Now(), id)
	return err
}
