package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/getstream/freelance-marketplace/models"
)

type ProjectRepository struct {
	db *sql.DB
}

func NewProjectRepository(db *sql.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

func (r *ProjectRepository) Create(project *models.Project) error {
	query := `INSERT INTO projects (id, client_id, title, description, location, status, budget_min, budget_max, currency, skills, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`
	
	now := time.Now()
	project.ID = uuid.New()
	project.CreatedAt = now
	project.UpdatedAt = now

	skillsJSON, _ := json.Marshal(project.Skills)

	_, err := r.db.Exec(query, project.ID, project.ClientID, project.Title, project.Description,
		project.Location, project.Status, project.BudgetMin, project.BudgetMax, project.Currency,
		skillsJSON, project.CreatedAt, project.UpdatedAt)
	return err
}

func (r *ProjectRepository) GetByID(id uuid.UUID) (*models.Project, error) {
	query := `SELECT id, client_id, title, description, location, status, budget_min, budget_max, currency, skills, created_at, updated_at, deleted_at
		FROM projects WHERE id = $1 AND deleted_at IS NULL`
	
	project := &models.Project{}
	var skillsJSON []byte
	err := r.db.QueryRow(query, id).Scan(
		&project.ID, &project.ClientID, &project.Title, &project.Description, &project.Location,
		&project.Status, &project.BudgetMin, &project.BudgetMax, &project.Currency, &skillsJSON,
		&project.CreatedAt, &project.UpdatedAt, &project.DeletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	json.Unmarshal(skillsJSON, &project.Skills)
	return project, nil
}

func (r *ProjectRepository) List(clientID *uuid.UUID, status *models.ProjectStatus, limit, offset int) ([]*models.Project, error) {
	query := `SELECT id, client_id, title, description, location, status, budget_min, budget_max, currency, skills, created_at, updated_at, deleted_at
		FROM projects WHERE deleted_at IS NULL`
	args := []interface{}{}
	argPos := 1

	if clientID != nil {
		query += fmt.Sprintf(" AND client_id = $%d", argPos)
		args = append(args, *clientID)
		argPos++
	}

	if status != nil {
		query += fmt.Sprintf(" AND status = $%d", argPos)
		args = append(args, *status)
		argPos++
	}

	query += " ORDER BY created_at DESC"
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argPos, argPos+1)
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []*models.Project
	for rows.Next() {
		project := &models.Project{}
		var skillsJSON []byte
		err := rows.Scan(
			&project.ID, &project.ClientID, &project.Title, &project.Description, &project.Location,
			&project.Status, &project.BudgetMin, &project.BudgetMax, &project.Currency, &skillsJSON,
			&project.CreatedAt, &project.UpdatedAt, &project.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		json.Unmarshal(skillsJSON, &project.Skills)
		projects = append(projects, project)
	}

	return projects, rows.Err()
}

func (r *ProjectRepository) Update(project *models.Project) error {
	query := `UPDATE projects SET title = $1, description = $2, location = $3, status = $4, 
		budget_min = $5, budget_max = $6, currency = $7, skills = $8, updated_at = $9 
		WHERE id = $10 AND deleted_at IS NULL`
	
	project.UpdatedAt = time.Now()
	skillsJSON, _ := json.Marshal(project.Skills)

	_, err := r.db.Exec(query, project.Title, project.Description, project.Location, project.Status,
		project.BudgetMin, project.BudgetMax, project.Currency, skillsJSON, project.UpdatedAt, project.ID)
	return err
}

func (r *ProjectRepository) Delete(id uuid.UUID) error {
	// Soft delete
	query := `UPDATE projects SET deleted_at = $1 WHERE id = $2 AND deleted_at IS NULL`
	_, err := r.db.Exec(query, time.Now(), id)
	return err
}
