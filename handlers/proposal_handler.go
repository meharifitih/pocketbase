package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/getstream/freelance-marketplace/models"
	"github.com/getstream/freelance-marketplace/repository"
)

type ProposalHandler struct {
	proposalRepo *repository.ProposalRepository
	projectRepo  *repository.ProjectRepository
}

func NewProposalHandler(proposalRepo *repository.ProposalRepository, projectRepo *repository.ProjectRepository) *ProposalHandler {
	return &ProposalHandler{
		proposalRepo: proposalRepo,
		projectRepo:  projectRepo,
	}
}

type CreateProposalRequest struct {
	ProjectID      uuid.UUID  `json:"project_id" binding:"required"`
	Message        string     `json:"message" binding:"required"`
	ProposedRate   *float64   `json:"proposed_rate,omitempty"`
	Currency       string     `json:"currency,omitempty"`
	EstimatedHours *int       `json:"estimated_hours,omitempty"`
}

type UpdateProposalStatusRequest struct {
	Status models.ProposalStatus `json:"status" binding:"required,oneof=accepted rejected withdrawn"`
}

func (h *ProposalHandler) Create(c *gin.Context) {
	var req CreateProposalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)
	userRole := c.MustGet("user_role").(string)

	if userRole != string(models.RoleFreelancer) {
		c.JSON(http.StatusForbidden, gin.H{"error": "only freelancers can create proposals"})
		return
	}

	// Verify project exists
	project, err := h.projectRepo.GetByID(req.ProjectID)
	if err != nil || project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	proposal := &models.Proposal{
		ProjectID:      req.ProjectID,
		FreelancerID:   userID,
		ClientID:       project.ClientID,
		Message:        req.Message,
		ProposedRate:   req.ProposedRate,
		Currency:       "USD",
		EstimatedHours: req.EstimatedHours,
		Status:         models.ProposalStatusSent,
	}

	if req.Currency != "" {
		proposal.Currency = req.Currency
	}

	if err := h.proposalRepo.Create(proposal); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create proposal"})
		return
	}

	c.JSON(http.StatusCreated, proposal)
}

func (h *ProposalHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid proposal ID"})
		return
	}

	proposal, err := h.proposalRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get proposal"})
		return
	}

	if proposal == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "proposal not found"})
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)
	if proposal.ClientID != userID && proposal.FreelancerID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "not authorized to view this proposal"})
		return
	}

	c.JSON(http.StatusOK, proposal)
}

func (h *ProposalHandler) ListByProject(c *gin.Context) {
	projectID, err := uuid.Parse(c.Param("project_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project ID"})
		return
	}

	proposals, err := h.proposalRepo.ListByProject(projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list proposals"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"proposals": proposals})
}

func (h *ProposalHandler) ListByFreelancer(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	proposals, err := h.proposalRepo.ListByFreelancer(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list proposals"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"proposals": proposals})
}

func (h *ProposalHandler) UpdateStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid proposal ID"})
		return
	}

	proposal, err := h.proposalRepo.GetByID(id)
	if err != nil || proposal == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "proposal not found"})
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)

	var req UpdateProposalStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Only client can accept/reject, freelancer can withdraw
	if req.Status == models.ProposalStatusWithdrawn {
		if proposal.FreelancerID != userID {
			c.JSON(http.StatusForbidden, gin.H{"error": "only the proposal creator can withdraw"})
			return
		}
	} else {
		if proposal.ClientID != userID {
			c.JSON(http.StatusForbidden, gin.H{"error": "only the project owner can accept/reject proposals"})
			return
		}
	}

	proposal.Status = req.Status
	if err := h.proposalRepo.Update(proposal); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update proposal"})
		return
	}

	c.JSON(http.StatusOK, proposal)
}

func (h *ProposalHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid proposal ID"})
		return
	}

	proposal, err := h.proposalRepo.GetByID(id)
	if err != nil || proposal == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "proposal not found"})
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)
	if proposal.FreelancerID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "not authorized to delete this proposal"})
		return
	}

	if err := h.proposalRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete proposal"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "proposal deleted"})
}
