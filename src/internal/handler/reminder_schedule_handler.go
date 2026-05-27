package handler

import (
	"net/http"
	"strconv"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/example/sales-commitment-api/src/internal/service"
	"github.com/gin-gonic/gin"
)

type ReminderScheduleHandler struct {
	svc service.ReminderScheduleService
}

func NewReminderScheduleHandler(svc service.ReminderScheduleService) *ReminderScheduleHandler {
	return &ReminderScheduleHandler{svc: svc}
}

func (h *ReminderScheduleHandler) CreateReminder(c *gin.Context) {
	var reminder models.ReminderSchedule
	if err := c.ShouldBindJSON(&reminder); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if err := h.svc.CreateReminder(&reminder); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, reminder)
}

func (h *ReminderScheduleHandler) GetReminder(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	reminder, err := h.svc.GetReminderByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "reminder not found"})
		return
	}
	
	c.JSON(http.StatusOK, reminder)
}

func (h *ReminderScheduleHandler) GetReminderByNo(c *gin.Context) {
	scheduleNo := c.Param("scheduleNo")
	
	reminder, err := h.svc.GetReminderByNo(scheduleNo)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "reminder not found"})
		return
	}
	
	c.JSON(http.StatusOK, reminder)
}

func (h *ReminderScheduleHandler) UpdateReminder(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	var reminder models.ReminderSchedule
	if err := c.ShouldBindJSON(&reminder); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	reminder.ID = uint(id)
	
	if err := h.svc.UpdateReminder(&reminder); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, reminder)
}

func (h *ReminderScheduleHandler) DeleteReminder(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	
	if err := h.svc.DeleteReminder(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "reminder deleted"})
}

func (h *ReminderScheduleHandler) ListReminders(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	
	offset := (page - 1) * pageSize
	
	reminders, total, err := h.svc.ListReminders(offset, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"data":  reminders,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

func (h *ReminderScheduleHandler) GetRemindersByCommitmentNo(c *gin.Context) {
	commitmentNo := c.Param("commitmentNo")
	
	reminders, err := h.svc.GetRemindersByCommitmentNo(commitmentNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, reminders)
}

func (h *ReminderScheduleHandler) SendPendingReminders(c *gin.Context) {
	if err := h.svc.SendPendingReminders(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "reminders sent"})
}
