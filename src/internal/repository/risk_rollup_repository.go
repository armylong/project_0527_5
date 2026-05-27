package repository

import (
	"github.com/example/sales-commitment-api/src/internal/models"
	"gorm.io/gorm"
)

type RiskRollupRepository interface {
	Create(rollup *models.RiskRollup) error
	GetByID(id uint) (*models.RiskRollup, error)
	GetByRollupNo(rollupNo string) (*models.RiskRollup, error)
	Update(rollup *models.RiskRollup) error
	Delete(id uint) error
	List(offset, limit int) ([]models.RiskRollup, int64, error)
	GetByCustomerAlias(customerAlias string) (*models.RiskRollup, error)
	DeleteByCustomerAlias(customerAlias string) error
	GetAll() ([]models.RiskRollup, error)
}

type riskRollupRepository struct {
	db *gorm.DB
}

func NewRiskRollupRepository(db *gorm.DB) RiskRollupRepository {
	return &riskRollupRepository{db: db}
}

func (r *riskRollupRepository) Create(rollup *models.RiskRollup) error {
	return r.db.Create(rollup).Error
}

func (r *riskRollupRepository) GetByID(id uint) (*models.RiskRollup, error) {
	var rollup models.RiskRollup
	err := r.db.First(&rollup, id).Error
	if err != nil {
		return nil, err
	}
	return &rollup, nil
}

func (r *riskRollupRepository) GetByRollupNo(rollupNo string) (*models.RiskRollup, error) {
	var rollup models.RiskRollup
	err := r.db.Where("rollup_no = ?", rollupNo).First(&rollup).Error
	if err != nil {
		return nil, err
	}
	return &rollup, nil
}

func (r *riskRollupRepository) Update(rollup *models.RiskRollup) error {
	return r.db.Save(rollup).Error
}

func (r *riskRollupRepository) Delete(id uint) error {
	return r.db.Delete(&models.RiskRollup{}, id).Error
}

func (r *riskRollupRepository) List(offset, limit int) ([]models.RiskRollup, int64, error) {
	var rollups []models.RiskRollup
	var total int64
	r.db.Model(&models.RiskRollup{}).Count(&total)
	err := r.db.Offset(offset).Limit(limit).Find(&rollups).Error
	return rollups, total, err
}

func (r *riskRollupRepository) GetByCustomerAlias(customerAlias string) (*models.RiskRollup, error) {
	var rollup models.RiskRollup
	err := r.db.Where("customer_alias = ?", customerAlias).First(&rollup).Error
	if err != nil {
		return nil, err
	}
	return &rollup, nil
}

func (r *riskRollupRepository) DeleteByCustomerAlias(customerAlias string) error {
	return r.db.Where("customer_alias = ?", customerAlias).Delete(&models.RiskRollup{}).Error
}

func (r *riskRollupRepository) GetAll() ([]models.RiskRollup, error) {
	var rollups []models.RiskRollup
	err := r.db.Find(&rollups).Error
	return rollups, err
}
