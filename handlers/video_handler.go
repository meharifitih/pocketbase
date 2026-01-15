package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/getstream/freelance-marketplace/repository"
	"github.com/getstream/freelance-marketplace/services"
)

type VideoHandler struct {
	streamService *services.StreamService
	projectRepo   *repository.ProjectRepository
	proposalRepo  *repository.ProposalRepository
}

func NewVideoHandler(streamService *services.StreamService, projectRepo *repository.ProjectRepository, proposalRepo *repository.ProposalRepository) *VideoHandler {
	return &VideoHandler{
		streamService: streamService,
		projectRepo:   projectRepo,
		proposalRepo:  proposalRepo,
	}
}

type CreateCallRequest struct {
	ProjectID uuid.UUID `json:"project_id" binding:"required"`
	CallType  string    `json:"call_type" binding:"required,oneof=video audio"`
}

func (h *VideoHandler) GetCallToken(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	token, err := h.streamService.CreateCallToken(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate call token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

func (h *VideoHandler) CreateCall(c *gin.Context) {
	var req CreateCallRequest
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

	// Verify user has access to the project
	if project.ClientID != userID {
		proposals, _ := h.proposalRepo.ListByProject(req.ProjectID)
		hasAccess := false
		for _, p := range proposals {
			if p.FreelancerID == userID && p.Status == "accepted" {
				hasAccess = true
				break
			}
		}
		if !hasAccess {
			c.JSON(http.StatusForbidden, gin.H{"error": "not authorized to create calls for this project"})
			return
		}
	}

	callData, err := h.streamService.CreateCall(req.ProjectID, req.CallType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create call"})
		return
	}

	c.JSON(http.StatusCreated, callData)
}
