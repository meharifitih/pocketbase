package repository

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/getstream/freelance-marketplace/models"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *models.User) error {
	query := `INSERT INTO users (id, email, password, first_name, last_name, role, avatar_url, bio, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	
	now := time.Now()
	user.ID = uuid.New()
	user.CreatedAt = now
	user.UpdatedAt = now

	_, err := r.db.Exec(query, user.ID, user.Email, user.Password, user.FirstName, user.LastName,
		user.Role, user.AvatarURL, user.Bio, user.CreatedAt, user.UpdatedAt)
	return err
}

func (r *UserRepository) GetByID(id uuid.UUID) (*models.User, error) {
	query := `SELECT id, email, password, first_name, last_name, role, avatar_url, bio, created_at, updated_at, deleted_at
		FROM users WHERE id = $1 AND deleted_at IS NULL`
	
	user := &models.User{}
	err := r.db.QueryRow(query, id).Scan(
		&user.ID, &user.Email, &user.Password, &user.FirstName, &user.LastName,
		&user.Role, &user.AvatarURL, &user.Bio, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}

func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	query := `SELECT id, email, password, first_name, last_name, role, avatar_url, bio, created_at, updated_at, deleted_at
		FROM users WHERE email = $1 AND deleted_at IS NULL`
	
	user := &models.User{}
	err := r.db.QueryRow(query, email).Scan(
		&user.ID, &user.Email, &user.Password, &user.FirstName, &user.LastName,
		&user.Role, &user.AvatarURL, &user.Bio, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}

func (r *UserRepository) Update(user *models.User) error {
	query := `UPDATE users SET email = $1, first_name = $2, last_name = $3, role = $4, 
		avatar_url = $5, bio = $6, updated_at = $7 WHERE id = $8 AND deleted_at IS NULL`
	
	user.UpdatedAt = time.Now()
	_, err := r.db.Exec(query, user.Email, user.FirstName, user.LastName, user.Role,
		user.AvatarURL, user.Bio, user.UpdatedAt, user.ID)
	return err
}

func (r *UserRepository) Delete(id uuid.UUID) error {
	// Soft delete
	query := `UPDATE users SET deleted_at = $1 WHERE id = $2 AND deleted_at IS NULL`
	_, err := r.db.Exec(query, time.Now(), id)
	return err
}
