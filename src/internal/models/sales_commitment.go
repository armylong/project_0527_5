package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SalesCommitment struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	CommitmentNo    string         `gorm:"uniqueIndex;size:50;not null" json:"commitmentNo"`
	CustomerAlias   string         `gorm:"size:200;not null" json:"customerAlias"`
	OpportunityNo   string         `gorm:"size:50" json:"opportunityNo"`
	CommitmentKind  string         `gorm:"size:100;not null" json:"commitmentKind"`
	PromisedBy      string         `gorm:"size:100;not null" json:"promisedBy"`
	PromisedAt      time.Time      `json:"promisedAt"`
	DueAt           time.Time      `json:"dueAt"`
	ImpactLevel     string         `gorm:"size:20;not null" json:"impactLevel"`
	Status          string         `gorm:"size:20;default:'open'" json:"status"`
	DeferralCount   int            `gorm:"default:0" json:"deferralCount"`
	CreatedAt       time.Time      `json:"createdAt"`
	UpdatedAt       time.Time      `json:"updatedAt"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
	Proofs          []FulfillmentProof `gorm:"foreignKey:CommitmentID" json:"proofs,omitempty"`
	Reminders       []ReminderSchedule `gorm:"foreignKey:CommitmentID" json:"reminders,omitempty"`
	Deferrals       []DeferralRequest `gorm:"foreignKey:CommitmentID" json:"deferrals,omitempty"`
	Escalations     []EscalationCase `gorm:"foreignKey:CommitmentID" json:"escalations,omitempty"`
}

func (sc *SalesCommitment) BeforeCreate(tx *gorm.DB) error {
	if sc.CommitmentNo == "" {
		sc.CommitmentNo = "SC-" + uuid.New().String()[:8]
	}
	return nil
}

func (sc *SalesCommitment) IsOverdue() bool {
	return time.Now().After(sc.DueAt)
}

func (sc *SalesCommitment) IsHighImpact() bool {
	return sc.ImpactLevel == "high"
}

func (sc *SalesCommitment) CanClose() bool {
	for _, proof := range sc.Proofs {
		if proof.CustomerAcknowledged {
			return true
		}
	}
	return false
}
