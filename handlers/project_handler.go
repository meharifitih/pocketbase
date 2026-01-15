package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/getstream/freelance-marketplace/models"
	"github.com/getstream/freelance-marketplace/repository"
)

type ProjectHandler struct {
	projectRepo *repository.ProjectRepository
}

func NewProjectHandler(projectRepo *repository.ProjectRepository) *ProjectHandler {
	return &ProjectHandler{
		projectRepo: projectRepo,
	}
}

type CreateProjectRequest struct {
	Title       string                 `json:"title" binding:"required"`
	Description string                 `json:"description" binding:"required"`
	Location    models.ProjectLocationType `json:"location" binding:"required,oneof=remote on-site hybrid"`
	Status      models.ProjectStatus   `json:"status,omitempty"`
	BudgetMin   *float64               `json:"budget_min,omitempty"`
	BudgetMax   *float64               `json:"budget_max,omitempty"`
	Currency    string                 `json:"currency,omitempty"`
	Skills      []string               `json:"skills,omitempty"`
}

type UpdateProjectRequest struct {
	Title       *string                 `json:"title,omitempty"`
	Description *string                 `json:"description,omitempty"`
	Location    *models.ProjectLocationType `json:"location,omitempty"`
	Status      *models.ProjectStatus   `json:"status,omitempty"`
	BudgetMin   *float64                `json:"budget_min,omitempty"`
	BudgetMax   *float64                `json:"budget_max,omitempty"`
	Currency    *string                 `json:"currency,omitempty"`
	Skills      []string                `json:"skills,omitempty"`
}

func (h *ProjectHandler) Create(c *gin.Context) {
	var req CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)
	userRole := c.MustGet("user_role").(string)

	if userRole != string(models.RoleClient) {
		c.JSON(http.StatusForbidden, gin.H{"error": "only clients can create projects"})
		return
	}

	project := &models.Project{
		ClientID:    userID,
		Title:       req.Title,
		Description: req.Description,
		Location:    req.Location,
		Status:      models.ProjectStatusDraft,
		BudgetMin:   req.BudgetMin,
		BudgetMax:   req.BudgetMax,
		Currency:    "USD",
		Skills:      req.Skills,
	}

	if req.Status != "" {
		project.Status = req.Status
	}
	if req.Currency != "" {
		project.Currency = req.Currency
	}

	if err := h.projectRepo.Create(project); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create project"})
		return
	}

	c.JSON(http.StatusCreated, project)
}

func (h *ProjectHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project ID"})
		return
	}

	project, err := h.projectRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get project"})
		return
	}

	if project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	c.JSON(http.StatusOK, project)
}

func (h *ProjectHandler) List(c *gin.Context) {
	limit := 20
	offset := 0

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	var clientID *uuid.UUID
	if clientIDStr := c.Query("client_id"); clientIDStr != "" {
		if id, err := uuid.Parse(clientIDStr); err == nil {
			clientID = &id
		}
	}

	var status *models.ProjectStatus
	if statusStr := c.Query("status"); statusStr != "" {
		s := models.ProjectStatus(statusStr)
		status = &s
	}

	projects, err := h.projectRepo.List(clientID, status, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list projects"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"projects": projects,
		"limit":    limit,
		"offset":   offset,
	})
}

func (h *ProjectHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project ID"})
		return
	}

	project, err := h.projectRepo.GetByID(id)
	if err != nil || project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)
	if project.ClientID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "not authorized to update this project"})
		return
	}

	var req UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Title != nil {
		project.Title = *req.Title
	}
	if req.Description != nil {
		project.Description = *req.Description
	}
	if req.Location != nil {
		project.Location = *req.Location
	}
	if req.Status != nil {
		project.Status = *req.Status
	}
	if req.BudgetMin != nil {
		project.BudgetMin = req.BudgetMin
	}
	if req.BudgetMax != nil {
		project.BudgetMax = req.BudgetMax
	}
	if req.Currency != nil {
		project.Currency = *req.Currency
	}
	if req.Skills != nil {
		project.Skills = req.Skills
	}

	if err := h.projectRepo.Update(project); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update project"})
		return
	}

	c.JSON(http.StatusOK, project)
}

func (h *ProjectHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project ID"})
		return
	}

	project, err := h.projectRepo.GetByID(id)
	if err != nil || project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)
	if project.ClientID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "not authorized to delete this project"})
		return
	}

	if err := h.projectRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete project"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "project deleted"})
}
