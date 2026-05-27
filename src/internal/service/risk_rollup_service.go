package service

import (
	"time"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/example/sales-commitment-api/src/internal/repository"
)

type RiskRollupService interface {
	CreateRollup(rollup *models.RiskRollup) error
	GetRollupByID(id uint) (*models.RiskRollup, error)
	GetRollupByNo(rollupNo string) (*models.RiskRollup, error)
	UpdateRollup(rollup *models.RiskRollup) error
	DeleteRollup(id uint) error
	ListRollups(offset, limit int) ([]models.RiskRollup, int64, error)
	GetRollupByCustomerAlias(customerAlias string) (*models.RiskRollup, error)
	RecalculateAllRollups() error
}

type riskRollupService struct {
	rollupRepo     repository.RiskRollupRepository
	commitmentRepo repository.SalesCommitmentRepository
}

func NewRiskRollupService(
	rollupRepo repository.RiskRollupRepository,
	commitmentRepo repository.SalesCommitmentRepository,
) RiskRollupService {
	return &riskRollupService{
		rollupRepo:     rollupRepo,
		commitmentRepo: commitmentRepo,
	}
}

func (s *riskRollupService) CreateRollup(rollup *models.RiskRollup) error {
	return s.rollupRepo.Create(rollup)
}

func (s *riskRollupService) GetRollupByID(id uint) (*models.RiskRollup, error) {
	return s.rollupRepo.GetByID(id)
}

func (s *riskRollupService) GetRollupByNo(rollupNo string) (*models.RiskRollup, error) {
	return s.rollupRepo.GetByRollupNo(rollupNo)
}

func (s *riskRollupService) UpdateRollup(rollup *models.RiskRollup) error {
	return s.rollupRepo.Update(rollup)
}

func (s *riskRollupService) DeleteRollup(id uint) error {
	return s.rollupRepo.Delete(id)
}

func (s *riskRollupService) ListRollups(offset, limit int) ([]models.RiskRollup, int64, error) {
	return s.rollupRepo.List(offset, limit)
}

func (s *riskRollupService) GetRollupByCustomerAlias(customerAlias string) (*models.RiskRollup, error) {
	return s.rollupRepo.GetByCustomerAlias(customerAlias)
}

func (s *riskRollupService) RecalculateAllRollups() error {
	commitments, err := s.commitmentRepo.GetOpenCommitments()
	if err != nil {
		return err
	}
	
	customerMap := make(map[string][]models.SalesCommitment)
	for _, c := range commitments {
		customerMap[c.CustomerAlias] = append(customerMap[c.CustomerAlias], c)
	}
	
	for customerAlias, customerCommitments := range customerMap {
		var overdueHighImpact int
		var openCommitments int
		var nextDueAt *time.Time
		
		for _, c := range customerCommitments {
			openCommitments++
			if c.IsOverdue() && c.IsHighImpact() {
				overdueHighImpact++
			}
			if nextDueAt == nil || c.DueAt.Before(*nextDueAt) {
				nextDueAt = &c.DueAt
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
	
	return nil
}
