package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/getstream/freelance-marketplace/models"
	"github.com/getstream/freelance-marketplace/repository"
)

type MilestoneHandler struct {
	milestoneRepo *repository.MilestoneRepository
	projectRepo   *repository.ProjectRepository
}

func NewMilestoneHandler(milestoneRepo *repository.MilestoneRepository, projectRepo *repository.ProjectRepository) *MilestoneHandler {
	return &MilestoneHandler{
		milestoneRepo: milestoneRepo,
		projectRepo:   projectRepo,
	}
}

type CreateMilestoneRequest struct {
	ProjectID   uuid.UUID  `json:"project_id" binding:"required"`
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description" binding:"required"`
	Amount      *float64   `json:"amount,omitempty"`
	Currency    string     `json:"currency,omitempty"`
	DueDate     *time.Time `json:"due_date,omitempty"`
}

type UpdateMilestoneRequest struct {
	Title       *string                `json:"title,omitempty"`
	Description *string                `json:"description,omitempty"`
	Amount      *float64               `json:"amount,omitempty"`
	Currency    *string                `json:"currency,omitempty"`
	DueDate     *time.Time             `json:"due_date,omitempty"`
	Status      *models.MilestoneStatus `json:"status,omitempty"`
}

func (h *MilestoneHandler) Create(c *gin.Context) {
	var req CreateMilestoneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify project exists and user has access
	project, err := h.projectRepo.GetByID(req.ProjectID)
	if err != nil || project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)
	if project.ClientID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "not authorized to create milestones for this project"})
		return
	}

	milestone := &models.Milestone{
		ProjectID:   req.ProjectID,
		Title:       req.Title,
		Description: req.Description,
		Amount:      req.Amount,
		Currency:    "USD",
		DueDate:     req.DueDate,
		Status:      models.MilestoneStatusPending,
	}

	if req.Currency != "" {
		milestone.Currency = req.Currency
	}

	if err := h.milestoneRepo.Create(milestone); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create milestone"})
		return
	}

	c.JSON(http.StatusCreated, milestone)
}

func (h *MilestoneHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid milestone ID"})
		return
	}

	milestone, err := h.milestoneRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get milestone"})
		return
	}

	if milestone == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "milestone not found"})
		return
	}

	// Verify user has access to the project
	project, _ := h.projectRepo.GetByID(milestone.ProjectID)
	if project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)
	// Check if user is client or has an accepted proposal
	userRole := c.MustGet("user_role").(string)
	if project.ClientID != userID && userRole != string(models.RoleFreelancer) {
		c.JSON(http.StatusForbidden, gin.H{"error": "not authorized to view this milestone"})
		return
	}

	c.JSON(http.StatusOK, milestone)
}

func (h *MilestoneHandler) ListByProject(c *gin.Context) {
	projectID, err := uuid.Parse(c.Param("project_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project ID"})
		return
	}

	milestones, err := h.milestoneRepo.ListByProject(projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list milestones"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"milestones": milestones})
}

func (h *MilestoneHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid milestone ID"})
		return
	}

	milestone, err := h.milestoneRepo.GetByID(id)
	if err != nil || milestone == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "milestone not found"})
		return
	}

	project, _ := h.projectRepo.GetByID(milestone.ProjectID)
	if project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)
	if project.ClientID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "not authorized to update this milestone"})
		return
	}

	var req UpdateMilestoneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Title != nil {
		milestone.Title = *req.Title
	}
	if req.Description != nil {
		milestone.Description = *req.Description
	}
	if req.Amount != nil {
		milestone.Amount = req.Amount
	}
	if req.Currency != nil {
		milestone.Currency = *req.Currency
	}
	if req.DueDate != nil {
		milestone.DueDate = req.DueDate
	}
	if req.Status != nil {
		milestone.Status = *req.Status
	}

	if err := h.milestoneRepo.Update(milestone); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update milestone"})
		return
	}

	c.JSON(http.StatusOK, milestone)
}

func (h *MilestoneHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid milestone ID"})
		return
	}

	milestone, err := h.milestoneRepo.GetByID(id)
	if err != nil || milestone == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "milestone not found"})
		return
	}

	project, _ := h.projectRepo.GetByID(milestone.ProjectID)
	if project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)
	if project.ClientID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "not authorized to delete this milestone"})
		return
	}

	if err := h.milestoneRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete milestone"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "milestone deleted"})
}
