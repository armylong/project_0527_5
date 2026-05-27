package repository

import (
	"github.com/example/sales-commitment-api/src/internal/models"
	"gorm.io/gorm"
)

type EscalationCaseRepository interface {
	Create(escalation *models.EscalationCase) error
	GetByID(id uint) (*models.EscalationCase, error)
	GetByCaseNo(caseNo string) (*models.EscalationCase, error)
	Update(escalation *models.EscalationCase) error
	Delete(id uint) error
	List(offset, limit int) ([]models.EscalationCase, int64, error)
	GetByCommitmentID(commitmentID uint) ([]models.EscalationCase, error)
	GetByCommitmentNo(commitmentNo string) ([]models.EscalationCase, error)
	GetOpenByCommitmentID(commitmentID uint) ([]models.EscalationCase, error)
	GetOpenEscalations() ([]models.EscalationCase, error)
}

type escalationCaseRepository struct {
	db *gorm.DB
}

func NewEscalationCaseRepository(db *gorm.DB) EscalationCaseRepository {
	return &escalationCaseRepository{db: db}
}

func (r *escalationCaseRepository) Create(escalation *models.EscalationCase) error {
	return r.db.Create(escalation).Error
}

func (r *escalationCaseRepository) GetByID(id uint) (*models.EscalationCase, error) {
	var escalation models.EscalationCase
	err := r.db.First(&escalation, id).Error
	if err != nil {
		return nil, err
	}
	return &escalation, nil
}

func (r *escalationCaseRepository) GetByCaseNo(caseNo string) (*models.EscalationCase, error) {
	var escalation models.EscalationCase
	err := r.db.Where("case_no = ?", caseNo).First(&escalation).Error
	if err != nil {
		return nil, err
	}
	return &escalation, nil
}

func (r *escalationCaseRepository) Update(escalation *models.EscalationCase) error {
	return r.db.Save(escalation).Error
}

func (r *escalationCaseRepository) Delete(id uint) error {
	return r.db.Delete(&models.EscalationCase{}, id).Error
}

func (r *escalationCaseRepository) List(offset, limit int) ([]models.EscalationCase, int64, error) {
	var escalations []models.EscalationCase
	var total int64
	r.db.Model(&models.EscalationCase{}).Count(&total)
	err := r.db.Offset(offset).Limit(limit).Find(&escalations).Error
	return escalations, total, err
}

func (r *escalationCaseRepository) GetByCommitmentID(commitmentID uint) ([]models.EscalationCase, error) {
	var escalations []models.EscalationCase
	err := r.db.Where("commitment_id = ?", commitmentID).Find(&escalations).Error
	return escalations, err
}

func (r *escalationCaseRepository) GetByCommitmentNo(commitmentNo string) ([]models.EscalationCase, error) {
	var escalations []models.EscalationCase
	err := r.db.Where("commitment_no = ?", commitmentNo).Find(&escalations).Error
	return escalations, err
}

func (r *escalationCaseRepository) GetOpenByCommitmentID(commitmentID uint) ([]models.EscalationCase, error) {
	var escalations []models.EscalationCase
	err := r.db.Where("commitment_id = ? AND status = ?", commitmentID, "open").Find(&escalations).Error
	return escalations, err
}

func (r *escalationCaseRepository) GetOpenEscalations() ([]models.EscalationCase, error) {
	var escalations []models.EscalationCase
	err := r.db.Where("status = ?", "open").Find(&escalations).Error
	return escalations, err
}
