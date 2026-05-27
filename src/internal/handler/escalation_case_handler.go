package handler

import (
	"net/http"
	"strconv"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/example/sales-commitment-api/src/internal/service"
	"github.com/gin-gonic/gin"
)

type EscalationCaseHandler struct {
	svc service.EscalationCaseService
}

func NewEscalationCaseHandler(svc service.EscalationCaseService) *EscalationCaseHandler {
	return &EscalationCaseHandler{svc: svc}
}

func (h *EscalationCaseHandler) CreateEscalation(c *gin.Context) {
	var escalation models.EscalationCase
	if err := c.ShouldBindJSON(&escalation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if err := h.svc.CreateEscalation(&escalation); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, escalation)
}

func (h *EscalationCaseHandler) GetEscalation(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	escalation, err := h.svc.GetEscalationByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "escalation not found"})
		return
	}
	
	c.JSON(http.StatusOK, escalation)
}

func (h *EscalationCaseHandler) GetEscalationByNo(c *gin.Context) {
	caseNo := c.Param("caseNo")
	
	escalation, err := h.svc.GetEscalationByNo(caseNo)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "escalation not found"})
		return
	}
	
	c.JSON(http.StatusOK, escalation)
}

func (h *EscalationCaseHandler) UpdateEscalation(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	var escalation models.EscalationCase
	if err := c.ShouldBindJSON(&escalation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	escalation.ID = uint(id)
	
	if err := h.svc.UpdateEscalation(&escalation); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, escalation)
}

func (h *EscalationCaseHandler) DeleteEscalation(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	if err := h.svc.DeleteEscalation(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "escalation deleted"})
}

func (h *EscalationCaseHandler) ListEscalations(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	offset := (page - 1) * pageSize
	
	escalations, total, err := h.svc.ListEscalations(offset, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":  escalations,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

func (h *EscalationCaseHandler) GetEscalationsByCommitmentNo(c *gin.Context) {
	commitmentNo := c.Param("commitmentNo")
	
	escalations, err := h.svc.GetEscalationsByCommitmentNo(commitmentNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, escalations)
}

func (h *EscalationCaseHandler) CloseEscalation(c *gin.Context) {
	caseNo := c.Param("caseNo")
	
	if err := h.svc.CloseEscalation(caseNo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "escalation closed"})
}
