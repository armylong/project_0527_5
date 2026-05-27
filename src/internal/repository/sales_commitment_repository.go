package repository

import (
	"time"

	"github.com/example/sales-commitment-api/src/internal/models"
	"gorm.io/gorm"
)

type SalesCommitmentRepository interface {
	Create(commitment *models.SalesCommitment) error
	GetByID(id uint) (*models.SalesCommitment, error)
	GetByCommitmentNo(commitmentNo string) (*models.SalesCommitment, error)
	Update(commitment *models.SalesCommitment) error
	Delete(id uint) error
	List(offset, limit int) ([]models.SalesCommitment, int64, error)
	GetOverdueCommitments() ([]models.SalesCommitment, error)
	GetHighImpactOverdue() ([]models.SalesCommitment, error)
	GetByCustomerAlias(customerAlias string) ([]models.SalesCommitment, error)
	GetOpenCommitments() ([]models.SalesCommitment, error)
	GetCommitmentsDueBefore(date time.Time) ([]models.SalesCommitment, error)
}

type salesCommitmentRepository struct {
	db *gorm.DB
}

func NewSalesCommitmentRepository(db *gorm.DB) SalesCommitmentRepository {
	return &salesCommitmentRepository{db: db}
}

func (r *salesCommitmentRepository) Create(commitment *models.SalesCommitment) error {
	return r.db.Create(commitment).Error
}

func (r *salesCommitmentRepository) GetByID(id uint) (*models.SalesCommitment, error) {
	var commitment models.SalesCommitment
	err := r.db.Preload("Proofs").Preload("Reminders").Preload("Deferrals").Preload("Escalations").
		First(&commitment, id).Error
	if err != nil {
		return nil, err
	}
	return &commitment, nil
}

func (r *salesCommitmentRepository) GetByCommitmentNo(commitmentNo string) (*models.SalesCommitment, error) {
	var commitment models.SalesCommitment
	err := r.db.Where("commitment_no = ?", commitmentNo).
		Preload("Proofs").Preload("Reminders").Preload("Deferrals").Preload("Escalations").
		First(&commitment).Error
	if err != nil {
		return nil, err
	}
	return &commitment, nil
}

func (r *salesCommitmentRepository) Update(commitment *models.SalesCommitment) error {
	return r.db.Save(commitment).Error
}

func (r *salesCommitmentRepository) Delete(id uint) error {
	return r.db.Delete(&models.SalesCommitment{}, id).Error
}

func (r *salesCommitmentRepository) List(offset, limit int) ([]models.SalesCommitment, int64, error) {
	var commitments []models.SalesCommitment
	var total int64
	r.db.Model(&models.SalesCommitment{}).Count(&total)
	err := r.db.Offset(offset).Limit(limit).Find(&commitments).Error
	return commitments, total, err
}

func (r *salesCommitmentRepository) GetOverdueCommitments() ([]models.SalesCommitment, error) {
	var commitments []models.SalesCommitment
	err := r.db.Where("due_at < ? AND status = ?", time.Now(), "open").
		Preload("Proofs").Find(&commitments).Error
	return commitments, err
}

func (r *salesCommitmentRepository) GetHighImpactOverdue() ([]models.SalesCommitment, error) {
	var commitments []models.SalesCommitment
	err := r.db.Where("due_at < ? AND status = ? AND impact_level = ?", 
		time.Now(), "open", "high").
		Preload("Proofs").Find(&commitments).Error
	return commitments, err
}

func (r *salesCommitmentRepository) GetByCustomerAlias(customerAlias string) ([]models.SalesCommitment, error) {
	var commitments []models.SalesCommitment
	err := r.db.Where("customer_alias = ?", customerAlias).
		Preload("Proofs").Find(&commitments).Error
	return commitments, err
}

func (r *salesCommitmentRepository) GetOpenCommitments() ([]models.SalesCommitment, error) {
	var commitments []models.SalesCommitment
	err := r.db.Where("status = ?", "open").Find(&commitments).Error
	return commitments, err
}

func (r *salesCommitmentRepository) GetCommitmentsDueBefore(date time.Time) ([]models.SalesCommitment, error) {
	var commitments []models.SalesCommitment
	err := r.db.Where("due_at <= ? AND status = ?", date, "open").Find(&commitments).Error
	return commitments, err
}
