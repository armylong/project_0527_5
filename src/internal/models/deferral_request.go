package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DeferralRequest struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	RequestNo     string         `gorm:"uniqueIndex;size:50;not null" json:"requestNo"`
	CommitmentID  uint           `gorm:"not null;index" json:"commitmentId"`
	CommitmentNo  string         `gorm:"size:50;not null;index" json:"commitmentNo"`
	OldDueAt      time.Time      `json:"oldDueAt"`
	RequestedDueAt time.Time     `json:"requestedDueAt"`
	ReasonText    string         `gorm:"type:text" json:"reasonText"`
	Status        string         `gorm:"size:20;default:'pending'" json:"status"`
	ApprovedAt    *time.Time     `json:"approvedAt"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
	Commitment    *SalesCommitment `gorm:"foreignKey:CommitmentID" json:"commitment,omitempty"`
}

func (dr *DeferralRequest) BeforeCreate(tx *gorm.DB) error {
	if dr.RequestNo == "" {
		dr.RequestNo = "DR-" + uuid.New().String()[:8]
	}
	return nil
}

func (dr *DeferralRequest) IsApproved() bool {
	return dr.Status == "approved" && dr.ApprovedAt != nil
}
