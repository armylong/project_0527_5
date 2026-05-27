package handler

import (
	"net/http"
	"strconv"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/example/sales-commitment-api/src/internal/service"
	"github.com/gin-gonic/gin"
)

type DeferralRequestHandler struct {
	svc service.DeferralRequestService
}

func NewDeferralRequestHandler(svc service.DeferralRequestService) *DeferralRequestHandler {
	return &DeferralRequestHandler{svc: svc}
}

func (h *DeferralRequestHandler) CreateDeferral(c *gin.Context) {
	var deferral models.DeferralRequest
	if err := c.ShouldBindJSON(&deferral); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if err := h.svc.CreateDeferral(&deferral); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, deferral)
}

func (h *DeferralRequestHandler) GetDeferral(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	deferral, err := h.svc.GetDeferralByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "deferral not found"})
		return
	}
	
	c.JSON(http.StatusOK, deferral)
}

func (h *DeferralRequestHandler) GetDeferralByNo(c *gin.Context) {
	requestNo := c.Param("requestNo")
	
	deferral, err := h.svc.GetDeferralByNo(requestNo)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "deferral not found"})
		return
	}
	
	c.JSON(http.StatusOK, deferral)
}

func (h *DeferralRequestHandler) UpdateDeferral(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	var deferral models.DeferralRequest
	if err := c.ShouldBindJSON(&deferral); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	deferral.ID = uint(id)
	
	if err := h.svc.UpdateDeferral(&deferral); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, deferral)
}

func (h *DeferralRequestHandler) DeleteDeferral(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	if err := h.svc.DeleteDeferral(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "deferral deleted"})
}

func (h *DeferralRequestHandler) ListDeferrals(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	offset := (page - 1) * pageSize
	
	deferrals, total, err := h.svc.ListDeferrals(offset, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":  deferrals,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

func (h *DeferralRequestHandler) GetDeferralsByCommitmentNo(c *gin.Context) {
	commitmentNo := c.Param("commitmentNo")
	
	deferrals, err := h.svc.GetDeferralsByCommitmentNo(commitmentNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, deferrals)
}

func (h *DeferralRequestHandler) ApproveDeferral(c *gin.Context) {
	requestNo := c.Param("requestNo")
	
	if err := h.svc.ApproveDeferral(requestNo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "deferral approved"})
}

func (h *DeferralRequestHandler) RejectDeferral(c *gin.Context) {
	requestNo := c.Param("requestNo")
	
	if err := h.svc.RejectDeferral(requestNo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "deferral rejected"})
}
