package repository

import (
	"github.com/example/sales-commitment-api/src/internal/models"
	"gorm.io/gorm"
)

type FulfillmentProofRepository interface {
	Create(proof *models.FulfillmentProof) error
	GetByID(id uint) (*models.FulfillmentProof, error)
	GetByProofNo(proofNo string) (*models.FulfillmentProof, error)
	Update(proof *models.FulfillmentProof) error
	Delete(id uint) error
	List(offset, limit int) ([]models.FulfillmentProof, int64, error)
	GetByCommitmentID(commitmentID uint) ([]models.FulfillmentProof, error)
	GetByCommitmentNo(commitmentNo string) ([]models.FulfillmentProof, error)
	GetAcknowledgedByCommitmentID(commitmentID uint) ([]models.FulfillmentProof, error)
}

type fulfillmentProofRepository struct {
	db *gorm.DB
}

func NewFulfillmentProofRepository(db *gorm.DB) FulfillmentProofRepository {
	return &fulfillmentProofRepository{db: db}
}

func (r *fulfillmentProofRepository) Create(proof *models.FulfillmentProof) error {
	return r.db.Create(proof).Error
}

func (r *fulfillmentProofRepository) GetByID(id uint) (*models.FulfillmentProof, error) {
	var proof models.FulfillmentProof
	err := r.db.First(&proof, id).Error
	if err != nil {
		return nil, err
	}
	return &proof, nil
}

func (r *fulfillmentProofRepository) GetByProofNo(proofNo string) (*models.FulfillmentProof, error) {
	var proof models.FulfillmentProof
	err := r.db.Where("proof_no = ?", proofNo).First(&proof).Error
	if err != nil {
		return nil, err
	}
	return &proof, nil
}

func (r *fulfillmentProofRepository) Update(proof *models.FulfillmentProof) error {
	return r.db.Save(proof).Error
}

func (r *fulfillmentProofRepository) Delete(id uint) error {
	return r.db.Delete(&models.FulfillmentProof{}, id).Error
}

func (r *fulfillmentProofRepository) List(offset, limit int) ([]models.FulfillmentProof, int64, error) {
	var proofs []models.FulfillmentProof
	var total int64
	r.db.Model(&models.FulfillmentProof{}).Count(&total)
	err := r.db.Offset(offset).Limit(limit).Find(&proofs).Error
	return proofs, total, err
}

func (r *fulfillmentProofRepository) GetByCommitmentID(commitmentID uint) ([]models.FulfillmentProof, error) {
	var proofs []models.FulfillmentProof
	err := r.db.Where("commitment_id = ?", commitmentID).Find(&proofs).Error
	return proofs, err
}

func (r *fulfillmentProofRepository) GetByCommitmentNo(commitmentNo string) ([]models.FulfillmentProof, error) {
	var proofs []models.FulfillmentProof
	err := r.db.Where("commitment_no = ?", commitmentNo).Find(&proofs).Error
	return proofs, err
}

func (r *fulfillmentProofRepository) GetAcknowledgedByCommitmentID(commitmentID uint) ([]models.FulfillmentProof, error) {
	var proofs []models.FulfillmentProof
	err := r.db.Where("commitment_id = ? AND customer_acknowledged = ?", commitmentID, true).Find(&proofs).Error
	return proofs, err
}
