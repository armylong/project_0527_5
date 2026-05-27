package handler

import (
	"net/http"
	"strconv"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/example/sales-commitment-api/src/internal/service"
	"github.com/gin-gonic/gin"
)

type SalesCommitmentHandler struct {
	svc service.SalesCommitmentService
}

func NewSalesCommitmentHandler(svc service.SalesCommitmentService) *SalesCommitmentHandler {
	return &SalesCommitmentHandler{svc: svc}
}

func (h *SalesCommitmentHandler) CreateCommitment(c *gin.Context) {
	var commitment models.SalesCommitment
	if err := c.ShouldBindJSON(&commitment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if err := h.svc.CreateCommitment(&commitment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, commitment)
}

func (h *SalesCommitmentHandler) GetCommitment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	commitment, err := h.svc.GetCommitmentByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "commitment not found"})
		return
	}
	
	c.JSON(http.StatusOK, commitment)
}

func (h *SalesCommitmentHandler) GetCommitmentByNo(c *gin.Context) {
	commitmentNo := c.Param("commitmentNo")
	
	commitment, err := h.svc.GetCommitmentByNo(commitmentNo)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "commitment not found"})
		return
	}
	
	c.JSON(http.StatusOK, commitment)
}

func (h *SalesCommitmentHandler) UpdateCommitment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	var commitment models.SalesCommitment
	if err := c.ShouldBindJSON(&commitment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	commitment.ID = uint(id)
	
	if err := h.svc.UpdateCommitment(&commitment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, commitment)
}

func (h *SalesCommitmentHandler) DeleteCommitment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	if err := h.svc.DeleteCommitment(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "commitment deleted"})
}

func (h *SalesCommitmentHandler) ListCommitments(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	offset := (page - 1) * pageSize
	
	commitments, total, err := h.svc.ListCommitments(offset, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":  commitments,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

func (h *SalesCommitmentHandler) CloseCommitment(c *gin.Context) {
	commitmentNo := c.Param("commitmentNo")
	
	if err := h.svc.CloseCommitment(commitmentNo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "commitment closed"})
}

func (h *SalesCommitmentHandler) GetOverdueCommitments(c *gin.Context) {
	commitments, err := h.svc.GetOverdueCommitments()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, commitments)
}

func (h *SalesCommitmentHandler) GetHighImpactOverdue(c *gin.Context) {
	commitments, err := h.svc.GetHighImpactOverdue()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, commitments)
}
