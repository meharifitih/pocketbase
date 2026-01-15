package repository

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/getstream/freelance-marketplace/models"
)

type ChatChannelRepository struct {
	db *sql.DB
}

func NewChatChannelRepository(db *sql.DB) *ChatChannelRepository {
	return &ChatChannelRepository{db: db}
}

func (r *ChatChannelRepository) Create(channel *models.ChatChannel) error {
	query := `INSERT INTO chat_channels (id, project_id, channel_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)`
	
	now := time.Now()
	channel.ID = uuid.New()
	channel.CreatedAt = now
	channel.UpdatedAt = now

	_, err := r.db.Exec(query, channel.ID, channel.ProjectID, channel.ChannelID, channel.CreatedAt, channel.UpdatedAt)
	return err
}

func (r *ChatChannelRepository) GetByProjectID(projectID uuid.UUID) (*models.ChatChannel, error) {
	query := `SELECT id, project_id, channel_id, created_at, updated_at, deleted_at
		FROM chat_channels WHERE project_id = $1 AND deleted_at IS NULL`
	
	channel := &models.ChatChannel{}
	err := r.db.QueryRow(query, projectID).Scan(
		&channel.ID, &channel.ProjectID, &channel.ChannelID, &channel.CreatedAt, &channel.UpdatedAt, &channel.DeletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return channel, err
}

func (r *ChatChannelRepository) GetByChannelID(channelID string) (*models.ChatChannel, error) {
	query := `SELECT id, project_id, channel_id, created_at, updated_at, deleted_at
		FROM chat_channels WHERE channel_id = $1 AND deleted_at IS NULL`
	
	channel := &models.ChatChannel{}
	err := r.db.QueryRow(query, channelID).Scan(
		&channel.ID, &channel.ProjectID, &channel.ChannelID, &channel.CreatedAt, &channel.UpdatedAt, &channel.DeletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return channel, err
}

func (r *ChatChannelRepository) Delete(id uuid.UUID) error {
	// Soft delete
	query := `UPDATE chat_channels SET deleted_at = $1 WHERE id = $2 AND deleted_at IS NULL`
	_, err := r.db.Exec(query, time.Now(), id)
	return err
}
