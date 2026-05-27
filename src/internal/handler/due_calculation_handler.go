package handler

import (
	"net/http"

	"github.com/example/sales-commitment-api/src/internal/service"
	"github.com/gin-gonic/gin"
)

type DueCalculationHandler struct {
	svc service.DueCalculationService
}

func NewDueCalculationHandler(svc service.DueCalculationService) *DueCalculationHandler {
	return &DueCalculationHandler{svc: svc}
}

func (h *DueCalculationHandler) CheckOverdueCommitments(c *gin.Context) {
	if err := h.svc.CheckOverdueCommitments(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "overdue commitments checked"})
}

func (h *DueCalculationHandler) ProcessReminders(c *gin.Context) {
	if err := h.svc.ProcessReminders(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "reminders processed"})
}

func (h *DueCalculationHandler) SeedData(c *gin.Context) {
	if err := h.svc.SeedData(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "seed data created"})
}
