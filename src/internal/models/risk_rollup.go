package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RiskRollup struct {
	ID               uint           `gorm:"primaryKey" json:"id"`
	RollupNo         string         `gorm:"uniqueIndex;size:50;not null" json:"rollupNo"`
	CustomerAlias    string         `gorm:"size:200;not null;index" json:"customerAlias"`
	OverdueHighImpact int           `gorm:"default:0" json:"overdueHighImpact"`
	OpenCommitments  int            `gorm:"default:0" json:"openCommitments"`
	NextDueAt        *time.Time     `json:"nextDueAt"`
	CalculatedAt     time.Time      `json:"calculatedAt"`
	CreatedAt        time.Time      `json:"createdAt"`
	UpdatedAt        time.Time      `json:"updatedAt"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}

func (rr *RiskRollup) BeforeCreate(tx *gorm.DB) error {
	if rr.RollupNo == "" {
		rr.RollupNo = "RR-" + uuid.New().String()[:8]
	}
	return nil
}
