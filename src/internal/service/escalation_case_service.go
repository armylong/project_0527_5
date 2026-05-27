package service

import (
	"time"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/example/sales-commitment-api/src/internal/repository"
)

type EscalationCaseService interface {
	CreateEscalation(escalation *models.EscalationCase) error
	GetEscalationByID(id uint) (*models.EscalationCase, error)
	GetEscalationByNo(caseNo string) (*models.EscalationCase, error)
	UpdateEscalation(escalation *models.EscalationCase) error
	DeleteEscalation(id uint) error
	ListEscalations(offset, limit int) ([]models.EscalationCase, int64, error)
	GetEscalationsByCommitmentNo(commitmentNo string) ([]models.EscalationCase, error)
	CloseEscalation(caseNo string) error
	CreateEscalationForHighImpactOverdue(commitmentNo string) error
}

type escalationCaseService struct {
	escalationRepo repository.EscalationCaseRepository
	commitmentRepo repository.SalesCommitmentRepository
}

func NewEscalationCaseService(
	escalationRepo repository.EscalationCaseRepository,
	commitmentRepo repository.SalesCommitmentRepository,
) EscalationCaseService {
	return &escalationCaseService{
		escalationRepo: escalationRepo,
		commitmentRepo: commitmentRepo,
	}
}

func (s *escalationCaseService) CreateEscalation(escalation *models.EscalationCase) error {
	commitment, err := s.commitmentRepo.GetByCommitmentNo(escalation.CommitmentNo)
	if err != nil {
		return err
	}
	
	escalation.CommitmentID = commitment.ID
	escalation.Status = "open"
	
	return s.escalationRepo.Create(escalation)
}

func (s *escalationCaseService) GetEscalationByID(id uint) (*models.EscalationCase, error) {
	return s.escalationRepo.GetByID(id)
}

func (s *escalationCaseService) GetEscalationByNo(caseNo string) (*models.EscalationCase, error) {
	return s.escalationRepo.GetByCaseNo(caseNo)
}

func (s *escalationCaseService) UpdateEscalation(escalation *models.EscalationCase) error {
	return s.escalationRepo.Update(escalation)
}

func (s *escalationCaseService) DeleteEscalation(id uint) error {
	return s.escalationRepo.Delete(id)
}

func (s *escalationCaseService) ListEscalations(offset, limit int) ([]models.EscalationCase, int64, error) {
	return s.escalationRepo.List(offset, limit)
}

func (s *escalationCaseService) GetEscalationsByCommitmentNo(commitmentNo string) ([]models.EscalationCase, error) {
	return s.escalationRepo.GetByCommitmentNo(commitmentNo)
}

func (s *escalationCaseService) CloseEscalation(caseNo string) error {
	escalation, err := s.escalationRepo.GetByCaseNo(caseNo)
	if err != nil {
		return err
	}
	
	now := time.Now()
	escalation.Status = "closed"
	escalation.ClosedAt = &now
	
	return s.escalationRepo.Update(escalation)
}

func (s *escalationCaseService) CreateEscalationForHighImpactOverdue(commitmentNo string) error {
	commitment, err := s.commitmentRepo.GetByCommitmentNo(commitmentNo)
	if err != nil {
		return err
	}
	
	if !commitment.IsHighImpact() || !commitment.IsOverdue() {
		return nil
	}
	
	openEscalations, err := s.escalationRepo.GetOpenByCommitmentID(commitment.ID)
	if err == nil && len(openEscalations) > 0 {
		return nil
	}
	
	escalation := &models.EscalationCase{
		CommitmentNo:    commitmentNo,
		EscalationLevel: 1,
		TriggeredByRule: "高影响承诺逾期自动升级",
		OwnerManager:    "待分配",
		Status:          "open",
	}
	
	return s.CreateEscalation(escalation)
}
