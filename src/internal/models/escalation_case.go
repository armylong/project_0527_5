package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EscalationCase struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	CaseNo          string         `gorm:"uniqueIndex;size:50;not null" json:"caseNo"`
	CommitmentID    uint           `gorm:"not null;index" json:"commitmentId"`
	CommitmentNo    string         `gorm:"size:50;not null;index" json:"commitmentNo"`
	EscalationLevel int            `gorm:"not null" json:"escalationLevel"`
	TriggeredByRule string         `gorm:"size:200" json:"triggeredByRule"`
	OwnerManager    string         `gorm:"size:100" json:"ownerManager"`
	Status          string         `gorm:"size:20;default:'open'" json:"status"`
	ClosedAt        *time.Time     `json:"closedAt"`
	CreatedAt       time.Time      `json:"createdAt"`
	UpdatedAt       time.Time      `json:"updatedAt"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
	Commitment      *SalesCommitment `gorm:"foreignKey:CommitmentID" json:"commitment,omitempty"`
}

func (ec *EscalationCase) BeforeCreate(tx *gorm.DB) error {
	if ec.CaseNo == "" {
		ec.CaseNo = "EC-" + uuid.New().String()[:8]
	}
	return nil
}

func (ec *EscalationCase) IsOpen() bool {
	return ec.Status == "open" && ec.ClosedAt == nil
}
