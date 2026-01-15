package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/getstream/freelance-marketplace/repository"
	"github.com/getstream/freelance-marketplace/services"
)

type ChatHandler struct {
	streamService *services.StreamService
	projectRepo   *repository.ProjectRepository
	proposalRepo  *repository.ProposalRepository
	chatRepo      *repository.ChatChannelRepository
}

func NewChatHandler(streamService *services.StreamService, projectRepo *repository.ProjectRepository, proposalRepo *repository.ProposalRepository, chatRepo *repository.ChatChannelRepository) *ChatHandler {
	return &ChatHandler{
		streamService: streamService,
		projectRepo:   projectRepo,
		proposalRepo:  proposalRepo,
		chatRepo:      chatRepo,
	}
}

type SendMessageRequest struct {
	Text string `json:"text" binding:"required"`
}

type CreateChannelRequest struct {
	ProjectID uuid.UUID `json:"project_id" binding:"required"`
}

func (h *ChatHandler) GetToken(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	token, err := h.streamService.GetChannelToken(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

func (h *ChatHandler) CreateChannel(c *gin.Context) {
	var req CreateChannelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)

	// Verify project exists
	project, err := h.projectRepo.GetByID(req.ProjectID)
	if err != nil || project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	// Check if user is client or has accepted proposal
	var freelancerID uuid.UUID
	if project.ClientID == userID {
		// Client creating channel - need to find accepted proposal
		proposals, _ := h.proposalRepo.ListByProject(req.ProjectID)
		for _, p := range proposals {
			if p.Status == "accepted" {
				freelancerID = p.FreelancerID
				break
			}
		}
		if freelancerID == (uuid.UUID{}) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no accepted proposal found for this project"})
			return
		}
	} else {
		// Check if user has accepted proposal
		proposals, _ := h.proposalRepo.ListByProject(req.ProjectID)
		found := false
		for _, p := range proposals {
			if p.FreelancerID == userID && p.Status == "accepted" {
				found = true
				freelancerID = userID
				break
			}
		}
		if !found {
			c.JSON(http.StatusForbidden, gin.H{"error": "you don't have an accepted proposal for this project"})
			return
		}
	}

	channel, err := h.streamService.CreateChannelForProject(req.ProjectID, project.ClientID, freelancerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create channel"})
		return
	}

	c.JSON(http.StatusCreated, channel)
}

func (h *ChatHandler) SendMessage(c *gin.Context) {
	channelID := c.Param("channel_id")
	userID := c.MustGet("user_id").(uuid.UUID)

	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify channel exists and user has access
	channel, err := h.chatRepo.GetByChannelID(channelID)
	if err != nil || channel == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "channel not found"})
		return
	}

	project, _ := h.projectRepo.GetByID(channel.ProjectID)
	if project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	// Verify user is part of the project
	if project.ClientID != userID {
		proposals, _ := h.proposalRepo.ListByProject(channel.ProjectID)
		hasAccess := false
		for _, p := range proposals {
			if p.FreelancerID == userID && p.Status == "accepted" {
				hasAccess = true
				break
			}
		}
		if !hasAccess {
			c.JSON(http.StatusForbidden, gin.H{"error": "not authorized to send messages in this channel"})
			return
		}
	}

	message, err := h.streamService.SendMessage(channelID, userID, req.Text)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to send message"})
		return
	}

	c.JSON(http.StatusOK, message)
}

func (h *ChatHandler) GetMessages(c *gin.Context) {
	channelID := c.Param("channel_id")
	userID := c.MustGet("user_id").(uuid.UUID)

	limit := 50
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	// Verify channel exists and user has access
	channel, err := h.chatRepo.GetByChannelID(channelID)
	if err != nil || channel == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "channel not found"})
		return
	}

	project, _ := h.projectRepo.GetByID(channel.ProjectID)
	if project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	// Verify user is part of the project
	if project.ClientID != userID {
		proposals, _ := h.proposalRepo.ListByProject(channel.ProjectID)
		hasAccess := false
		for _, p := range proposals {
			if p.FreelancerID == userID && p.Status == "accepted" {
				hasAccess = true
				break
			}
		}
		if !hasAccess {
			c.JSON(http.StatusForbidden, gin.H{"error": "not authorized to view messages in this channel"})
			return
		}
	}

	messages, err := h.streamService.GetMessages(channelID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get messages"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"messages": messages})
}
