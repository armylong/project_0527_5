package repository

import (
	"github.com/example/sales-commitment-api/src/internal/models"
	"gorm.io/gorm"
)

type DeferralRequestRepository interface {
	Create(deferral *models.DeferralRequest) error
	GetByID(id uint) (*models.DeferralRequest, error)
	GetByRequestNo(requestNo string) (*models.DeferralRequest, error)
	Update(deferral *models.DeferralRequest) error
	Delete(id uint) error
	List(offset, limit int) ([]models.DeferralRequest, int64, error)
	GetByCommitmentID(commitmentID uint) ([]models.DeferralRequest, error)
	GetByCommitmentNo(commitmentNo string) ([]models.DeferralRequest, error)
	GetApprovedByCommitmentID(commitmentID uint) ([]models.DeferralRequest, error)
	CountApprovedByCommitmentID(commitmentID uint) (int64, error)
}

type deferralRequestRepository struct {
	db *gorm.DB
}

func NewDeferralRequestRepository(db *gorm.DB) DeferralRequestRepository {
	return &deferralRequestRepository{db: db}
}

func (r *deferralRequestRepository) Create(deferral *models.DeferralRequest) error {
	return r.db.Create(deferral).Error
}

func (r *deferralRequestRepository) GetByID(id uint) (*models.DeferralRequest, error) {
	var deferral models.DeferralRequest
	err := r.db.First(&deferral, id).Error
	if err != nil {
		return nil, err
	}
	return &deferral, nil
}

func (r *deferralRequestRepository) GetByRequestNo(requestNo string) (*models.DeferralRequest, error) {
	var deferral models.DeferralRequest
	err := r.db.Where("request_no = ?", requestNo).First(&deferral).Error
	if err != nil {
		return nil, err
	}
	return &deferral, nil
}

func (r *deferralRequestRepository) Update(deferral *models.DeferralRequest) error {
	return r.db.Save(deferral).Error
}

func (r *deferralRequestRepository) Delete(id uint) error {
	return r.db.Delete(&models.DeferralRequest{}, id).Error
}

func (r *deferralRequestRepository) List(offset, limit int) ([]models.DeferralRequest, int64, error) {
	var deferrals []models.DeferralRequest
	var total int64
	r.db.Model(&models.DeferralRequest{}).Count(&total)
	err := r.db.Offset(offset).Limit(limit).Find(&deferrals).Error
	return deferrals, total, err
}

func (r *deferralRequestRepository) GetByCommitmentID(commitmentID uint) ([]models.DeferralRequest, error) {
	var deferrals []models.DeferralRequest
	err := r.db.Where("commitment_id = ?", commitmentID).Find(&deferrals).Error
	return deferrals, err
}

func (r *deferralRequestRepository) GetByCommitmentNo(commitmentNo string) ([]models.DeferralRequest, error) {
	var deferrals []models.DeferralRequest
	err := r.db.Where("commitment_no = ?", commitmentNo).Find(&deferrals).Error
	return deferrals, err
}

func (r *deferralRequestRepository) GetApprovedByCommitmentID(commitmentID uint) ([]models.DeferralRequest, error) {
	var deferrals []models.DeferralRequest
	err := r.db.Where("commitment_id = ? AND status = ?", commitmentID, "approved").Find(&deferrals).Error
	return deferrals, err
}

func (r *deferralRequestRepository) CountApprovedByCommitmentID(commitmentID uint) (int64, error) {
	var count int64
	err := r.db.Model(&models.DeferralRequest{}).
		Where("commitment_id = ? AND status = ?", commitmentID, "approved").
		Count(&count).Error
	return count, err
}
