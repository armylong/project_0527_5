package handler

import (
	"net/http"
	"strconv"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/example/sales-commitment-api/src/internal/service"
	"github.com/gin-gonic/gin"
)

type RiskRollupHandler struct {
	svc service.RiskRollupService
}

func NewRiskRollupHandler(svc service.RiskRollupService) *RiskRollupHandler {
	return &RiskRollupHandler{svc: svc}
}

func (h *RiskRollupHandler) CreateRollup(c *gin.Context) {
	var rollup models.RiskRollup
	if err := c.ShouldBindJSON(&rollup); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if err := h.svc.CreateRollup(&rollup); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, rollup)
}

func (h *RiskRollupHandler) GetRollup(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	rollup, err := h.svc.GetRollupByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rollup not found"})
		return
	}
	
	c.JSON(http.StatusOK, rollup)
}

func (h *RiskRollupHandler) GetRollupByNo(c *gin.Context) {
	rollupNo := c.Param("rollupNo")
	
	rollup, err := h.svc.GetRollupByNo(rollupNo)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rollup not found"})
		return
	}
	
	c.JSON(http.StatusOK, rollup)
}

func (h *RiskRollupHandler) UpdateRollup(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	var rollup models.RiskRollup
	if err := c.ShouldBindJSON(&rollup); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	rollup.ID = uint(id)
	
	if err := h.svc.UpdateRollup(&rollup); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, rollup)
}

func (h *RiskRollupHandler) DeleteRollup(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	if err := h.svc.DeleteRollup(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "rollup deleted"})
}

func (h *RiskRollupHandler) ListRollups(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	offset := (page - 1) * pageSize
	
	rollups, total, err := h.svc.ListRollups(offset, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":  rollups,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

func (h *RiskRollupHandler) GetRollupByCustomerAlias(c *gin.Context) {
	customerAlias := c.Param("customerAlias")
	
	rollup, err := h.svc.GetRollupByCustomerAlias(customerAlias)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rollup not found"})
		return
	}
	
	c.JSON(http.StatusOK, rollup)
}

func (h *RiskRollupHandler) RecalculateAllRollups(c *gin.Context) {
	if err := h.svc.RecalculateAllRollups(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "rollups recalculated"})
}
