package service

import (
	"time"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/example/sales-commitment-api/src/internal/repository"
)

type FulfillmentProofService interface {
	CreateProof(proof *models.FulfillmentProof) error
	GetProofByID(id uint) (*models.FulfillmentProof, error)
	GetProofByNo(proofNo string) (*models.FulfillmentProof, error)
	UpdateProof(proof *models.FulfillmentProof) error
	DeleteProof(id uint) error
	ListProofs(offset, limit int) ([]models.FulfillmentProof, int64, error)
	GetProofsByCommitmentNo(commitmentNo string) ([]models.FulfillmentProof, error)
}

type fulfillmentProofService struct {
	proofRepo      repository.FulfillmentProofRepository
	commitmentRepo repository.SalesCommitmentRepository
	rollupRepo     repository.RiskRollupRepository
}

func NewFulfillmentProofService(
	proofRepo repository.FulfillmentProofRepository,
	commitmentRepo repository.SalesCommitmentRepository,
	rollupRepo repository.RiskRollupRepository,
) FulfillmentProofService {
	return &fulfillmentProofService{
		proofRepo:      proofRepo,
		commitmentRepo: commitmentRepo,
		rollupRepo:     rollupRepo,
	}
}

func (s *fulfillmentProofService) CreateProof(proof *models.FulfillmentProof) error {
	commitment, err := s.commitmentRepo.GetByCommitmentNo(proof.CommitmentNo)
	if err != nil {
		return err
	}
	
	proof.CommitmentID = commitment.ID
	
	if err := s.proofRepo.Create(proof); err != nil {
		return err
	}
	
	go s.updateCommitmentAndRollup(commitment)
	
	return nil
}

func (s *fulfillmentProofService) GetProofByID(id uint) (*models.FulfillmentProof, error) {
	return s.proofRepo.GetByID(id)
}

func (s *fulfillmentProofService) GetProofByNo(proofNo string) (*models.FulfillmentProof, error) {
	return s.proofRepo.GetByProofNo(proofNo)
}

func (s *fulfillmentProofService) UpdateProof(proof *models.FulfillmentProof) error {
	if err := s.proofRepo.Update(proof); err != nil {
		return err
	}
	
	commitment, err := s.commitmentRepo.GetByID(proof.CommitmentID)
	if err != nil {
		return err
	}
	
	go s.updateCommitmentAndRollup(commitment)
	
	return nil
}

func (s *fulfillmentProofService) DeleteProof(id uint) error {
	proof, err := s.proofRepo.GetByID(id)
	if err != nil {
		return err
	}
	
	if err := s.proofRepo.Delete(id); err != nil {
		return err
	}
	
	commitment, err := s.commitmentRepo.GetByID(proof.CommitmentID)
	if err != nil {
		return err
	}
	
	go s.updateCommitmentAndRollup(commitment)
	
	return nil
}

func (s *fulfillmentProofService) ListProofs(offset, limit int) ([]models.FulfillmentProof, int64, error) {
	return s.proofRepo.List(offset, limit)
}

func (s *fulfillmentProofService) GetProofsByCommitmentNo(commitmentNo string) ([]models.FulfillmentProof, error) {
	return s.proofRepo.GetByCommitmentNo(commitmentNo)
}

func (s *fulfillmentProofService) updateCommitmentAndRollup(commitment *models.SalesCommitment) {
	proofs, err := s.proofRepo.GetByCommitmentID(commitment.ID)
	if err != nil {
		return
	}
	
	commitment.Proofs = proofs
	
	rollups, _ := s.rollupRepo.GetAll()
	for _, rollup := range rollups {
		if rollup.CustomerAlias == commitment.CustomerAlias {
			s.updateRiskRollup(commitment.CustomerAlias)
			break
		}
	}
}

func (s *fulfillmentProofService) updateRiskRollup(customerAlias string) {
	commitments, err := s.commitmentRepo.GetByCustomerAlias(customerAlias)
	if err != nil {
		return
	}
	
	var overdueHighImpact int
	var openCommitments int
	var nextDueAt *time.Time
	
	for _, c := range commitments {
		if c.Status == "open" {
			openCommitments++
			if c.IsOverdue() && c.IsHighImpact() {
				overdueHighImpact++
			}
			if nextDueAt == nil || c.DueAt.Before(*nextDueAt) {
				nextDueAt = &c.DueAt
			}
		}
	}
	
	existingRollup, err := s.rollupRepo.GetByCustomerAlias(customerAlias)
	if err != nil {
		rollup := &models.RiskRollup{
			CustomerAlias:     customerAlias,
			OverdueHighImpact: overdueHighImpact,
			OpenCommitments:   openCommitments,
			NextDueAt:         nextDueAt,
			CalculatedAt:      time.Now(),
		}
		s.rollupRepo.Create(rollup)
	} else {
		existingRollup.OverdueHighImpact = overdueHighImpact
		existingRollup.OpenCommitments = openCommitments
		existingRollup.NextDueAt = nextDueAt
		existingRollup.CalculatedAt = time.Now()
		s.rollupRepo.Update(existingRollup)
	}
}
