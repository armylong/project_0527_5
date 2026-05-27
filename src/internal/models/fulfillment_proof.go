package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type FulfillmentProof struct {
	ID                   uint           `gorm:"primaryKey" json:"id"`
	ProofNo              string         `gorm:"uniqueIndex;size:50;not null" json:"proofNo"`
	CommitmentID         uint           `gorm:"not null;index" json:"commitmentId"`
	CommitmentNo         string         `gorm:"size:50;not null;index" json:"commitmentNo"`
	ProofChannel         string         `gorm:"size:100;not null" json:"proofChannel"`
	CustomerAcknowledged bool           `gorm:"default:false" json:"customerAcknowledged"`
	ProvidedAt           time.Time      `json:"providedAt"`
	ProofSummary         string         `gorm:"type:text" json:"proofSummary"`
	CreatedAt            time.Time      `json:"createdAt"`
	UpdatedAt            time.Time      `json:"updatedAt"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`
	Commitment           *SalesCommitment `gorm:"foreignKey:CommitmentID" json:"commitment,omitempty"`
}

func (fp *FulfillmentProof) BeforeCreate(tx *gorm.DB) error {
	if fp.ProofNo == "" {
		fp.ProofNo = "FP-" + uuid.New().String()[:8]
	}
	return nil
}
