package handler

import (
	"net/http"
	"strconv"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/example/sales-commitment-api/src/internal/service"
	"github.com/gin-gonic/gin"
)

type FulfillmentProofHandler struct {
	svc service.FulfillmentProofService
}

func NewFulfillmentProofHandler(svc service.FulfillmentProofService) *FulfillmentProofHandler {
	return &FulfillmentProofHandler{svc: svc}
}

func (h *FulfillmentProofHandler) CreateProof(c *gin.Context) {
	var proof models.FulfillmentProof
	if err := c.ShouldBindJSON(&proof); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if err := h.svc.CreateProof(&proof); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, proof)
}

func (h *FulfillmentProofHandler) GetProof(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	proof, err := h.svc.GetProofByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "proof not found"})
		return
	}
	
	c.JSON(http.StatusOK, proof)
}

func (h *FulfillmentProofHandler) GetProofByNo(c *gin.Context) {
	proofNo := c.Param("proofNo")
	
	proof, err := h.svc.GetProofByNo(proofNo)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "proof not found"})
		return
	}
	
	c.JSON(http.StatusOK, proof)
}

func (h *FulfillmentProofHandler) UpdateProof(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	var proof models.FulfillmentProof
	if err := c.ShouldBindJSON(&proof); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	proof.ID = uint(id)
	
	if err := h.svc.UpdateProof(&proof); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, proof)
}

func (h *FulfillmentProofHandler) DeleteProof(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	if err := h.svc.DeleteProof(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "proof deleted"})
}

func (h *FulfillmentProofHandler) ListProofs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	offset := (page - 1) * pageSize
	
	proofs, total, err := h.svc.ListProofs(offset, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":  proofs,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

func (h *FulfillmentProofHandler) GetProofsByCommitmentNo(c *gin.Context) {
	commitmentNo := c.Param("commitmentNo")
	
	proofs, err := h.svc.GetProofsByCommitmentNo(commitmentNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, proofs)
}
