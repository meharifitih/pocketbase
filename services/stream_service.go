package services

import (
	"context"
	"fmt"
	"time"

	stream "github.com/GetStream/stream-chat-go/v6"
	"github.com/getstream/freelance-marketplace/config"
	"github.com/getstream/freelance-marketplace/models"
	"github.com/getstream/freelance-marketplace/repository"
	"github.com/google/uuid"
)

type StreamService struct {
	chatClient *stream.Client
	cfg        *config.Config
	chatRepo   *repository.ChatChannelRepository
}

func NewStreamService(cfg *config.Config, chatRepo *repository.ChatChannelRepository) (*StreamService, error) {
	chatClient, err := stream.NewClient(cfg.GetStream.APIKey, cfg.GetStream.APISecret)
	if err != nil {
		return nil, fmt.Errorf("failed to create stream chat client: %w", err)
	}

	return &StreamService{
		chatClient: chatClient,
		cfg:        cfg,
		chatRepo:   chatRepo,
	}, nil
}

// Chat Functions

func (s *StreamService) CreateChannelForProject(projectID uuid.UUID, clientID, freelancerID uuid.UUID) (*models.ChatChannel, error) {
	ctx := context.Background()

	// Check if channel already exists
	existing, _ := s.chatRepo.GetByProjectID(projectID)
	if existing != nil {
		return existing, nil
	}

	// Create channel ID
	channelID := fmt.Sprintf("project-%s", projectID.String())

	// Create channel in GetStream
	channel, err := s.chatClient.CreateChannel(ctx, "messaging", channelID, clientID.String(), &stream.ChannelRequest{
		Members: []string{
			clientID.String(),
			freelancerID.String(),
		},
		ExtraData: map[string]interface{}{
			"project_id": projectID.String(),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create stream channel: %w", err)
	}

	// Save to database
	chatChannel := &models.ChatChannel{
		ProjectID: projectID,
		ChannelID: channel.Channel.ID,
	}
	if err := s.chatRepo.Create(chatChannel); err != nil {
		return nil, fmt.Errorf("failed to save chat channel: %w", err)
	}

	return chatChannel, nil
}

func (s *StreamService) GetChannelToken(userID uuid.UUID) (string, error) {
	// CreateToken(userID, expiration, issuedAt, ...)
	// expiration: 24 hours from now
	expiration := time.Now().Add(24 * time.Hour)
	token, err := s.chatClient.CreateToken(userID.String(), expiration)
	if err != nil {
		return "", fmt.Errorf("failed to create token: %w", err)
	}
	return token, nil
}

func (s *StreamService) SendMessage(channelID string, userID uuid.UUID, text string) (*stream.Message, error) {
	ctx := context.Background()
	channel := s.chatClient.Channel("messaging", channelID)

	messageResp, err := channel.SendMessage(ctx, &stream.Message{
		User: &stream.User{
			ID: userID.String(),
		},
		Text: text,
	}, userID.String())
	if err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}

	return messageResp.Message, nil
}

func (s *StreamService) GetMessages(channelID string, limit int) ([]*stream.Message, error) {
	ctx := context.Background()
	channel := s.chatClient.Channel("messaging", channelID)

	// Query channel to get messages
	// Pass nil for Messages to use default pagination, or use GetReplies for message history
	response, err := channel.Query(ctx, &stream.QueryRequest{})
	if err != nil {
		return nil, fmt.Errorf("failed to get messages: %w", err)
	}

	// Return messages, limiting to requested count
	messages := response.Messages
	if len(messages) > limit {
		messages = messages[:limit]
	}

	return messages, nil
}

// Video/Audio Call Functions
// Note: GetStream Video integration requires the Stream Video Go SDK
// For production, integrate with: https://getstream.io/video/docs/api/
// The token generation below uses the same API key/secret pattern

func (s *StreamService) CreateCallToken(userID uuid.UUID) (string, error) {
	// Create a token for video/audio calls
	// Stream Video uses JWT tokens - using the same pattern as chat tokens
	// In production, use the official Stream Video Go SDK
	// For now, we generate a token using the chat client pattern
	// The frontend can use this token with Stream Video SDK

	// Using chat token generation as a placeholder
	// Replace with actual Stream Video token generation when SDK is integrated
	expiration := time.Now().Add(24 * time.Hour)
	token, err := s.chatClient.CreateToken(userID.String(), expiration)
	if err != nil {
		return "", fmt.Errorf("failed to create video token: %w", err)
	}
	return token, nil
}

func (s *StreamService) CreateCall(projectID uuid.UUID, callType string) (map[string]interface{}, error) {
	// callType: "video" or "audio"
	callID := fmt.Sprintf("call-%s-%d", projectID.String(), time.Now().Unix())

	// Create call metadata
	// In production, use Stream Video SDK to create actual calls
	// See: https://getstream.io/video/docs/api/
	callData := map[string]interface{}{
		"id":         callID,
		"type":       callType,
		"created_by": "system",
		"custom": map[string]interface{}{
			"project_id": projectID.String(),
		},
		// Stream Video API endpoint would be used here
		// Example: POST to https://video.stream-io-api.com/video/call/create
	}

	return callData, nil
}

func (s *StreamService) GetCallToken(userID uuid.UUID, callID string) (string, error) {
	// Generate token for joining a call
	return s.CreateCallToken(userID)
}
