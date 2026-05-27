package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ReminderSchedule struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	ScheduleNo     string         `gorm:"uniqueIndex;size:50;not null" json:"scheduleNo"`
	CommitmentID   uint           `gorm:"not null;index" json:"commitmentId"`
	CommitmentNo   string         `gorm:"size:50;not null;index" json:"commitmentNo"`
	RemindAt       time.Time      `json:"remindAt"`
	ReminderReason string         `gorm:"size:200" json:"reminderReason"`
	SentFlag       bool           `gorm:"default:false" json:"sentFlag"`
	AcknowledgedAt *time.Time     `json:"acknowledgedAt"`
	CreatedAt      time.Time      `json:"createdAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
	Commitment     *SalesCommitment `gorm:"foreignKey:CommitmentID" json:"commitment,omitempty"`
}

func (rs *ReminderSchedule) BeforeCreate(tx *gorm.DB) error {
	if rs.ScheduleNo == "" {
		rs.ScheduleNo = "RM-" + uuid.New().String()[:8]
	}
	return nil
}
