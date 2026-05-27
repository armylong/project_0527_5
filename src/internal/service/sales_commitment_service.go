package service

import (
	"errors"
	"time"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/example/sales-commitment-api/src/internal/repository"
)

type SalesCommitmentService interface {
	CreateCommitment(commitment *models.SalesCommitment) error
	GetCommitmentByID(id uint) (*models.SalesCommitment, error)
	GetCommitmentByNo(commitmentNo string) (*models.SalesCommitment, error)
	UpdateCommitment(commitment *models.SalesCommitment) error
	DeleteCommitment(id uint) error
	ListCommitments(offset, limit int) ([]models.SalesCommitment, int64, error)
	CloseCommitment(commitmentNo string) error
	GetOverdueCommitments() ([]models.SalesCommitment, error)
	GetHighImpactOverdue() ([]models.SalesCommitment, error)
}

type salesCommitmentService struct {
	commitmentRepo repository.SalesCommitmentRepository
	proofRepo      repository.FulfillmentProofRepository
	reminderRepo   repository.ReminderScheduleRepository
	escalationRepo repository.EscalationCaseRepository
	rollupRepo     repository.RiskRollupRepository
	advanceDays    int
}

func NewSalesCommitmentService(
	commitmentRepo repository.SalesCommitmentRepository,
	proofRepo repository.FulfillmentProofRepository,
	reminderRepo repository.ReminderScheduleRepository,
	escalationRepo repository.EscalationCaseRepository,
	rollupRepo repository.RiskRollupRepository,
	advanceDays int,
) SalesCommitmentService {
	return &salesCommitmentService{
		commitmentRepo: commitmentRepo,
		proofRepo:      proofRepo,
		reminderRepo:   reminderRepo,
		escalationRepo: escalationRepo,
		rollupRepo:     rollupRepo,
		advanceDays:    advanceDays,
	}
}

func (s *salesCommitmentService) CreateCommitment(commitment *models.SalesCommitment) error {
	commitment.Status = "open"
	commitment.DeferralCount = 0
	
	if err := s.commitmentRepo.Create(commitment); err != nil {
		return err
	}
	
	remindAt := commitment.DueAt.AddDate(0, 0, -s.advanceDays)
	reminder := &models.ReminderSchedule{
		CommitmentID:   commitment.ID,
		CommitmentNo:   commitment.CommitmentNo,
		RemindAt:       remindAt,
		ReminderReason: "承诺即将到期",
		SentFlag:       false,
	}
	
	if err := s.reminderRepo.Create(reminder); err != nil {
		return err
	}
	
	go s.updateRiskRollup(commitment.CustomerAlias)
	
	return nil
}

func (s *salesCommitmentService) GetCommitmentByID(id uint) (*models.SalesCommitment, error) {
	return s.commitmentRepo.GetByID(id)
}

func (s *salesCommitmentService) GetCommitmentByNo(commitmentNo string) (*models.SalesCommitment, error) {
	return s.commitmentRepo.GetByCommitmentNo(commitmentNo)
}

func (s *salesCommitmentService) UpdateCommitment(commitment *models.SalesCommitment) error {
	return s.commitmentRepo.Update(commitment)
}

func (s *salesCommitmentService) DeleteCommitment(id uint) error {
	return s.commitmentRepo.Delete(id)
}

func (s *salesCommitmentService) ListCommitments(offset, limit int) ([]models.SalesCommitment, int64, error) {
	return s.commitmentRepo.List(offset, limit)
}

func (s *salesCommitmentService) CloseCommitment(commitmentNo string) error {
	commitment, err := s.commitmentRepo.GetByCommitmentNo(commitmentNo)
	if err != nil {
		return err
	}
	
	proofs, err := s.proofRepo.GetByCommitmentID(commitment.ID)
	if err != nil {
		return err
	}
	
	hasAcknowledged := false
	for _, proof := range proofs {
		if proof.CustomerAcknowledged {
			hasAcknowledged = true
			break
		}
	}
	
	if !hasAcknowledged {
		return errors.New("无法关闭承诺：没有客户确认的证据")
	}
	
	commitment.Status = "closed"
	if err := s.commitmentRepo.Update(commitment); err != nil {
		return err
	}
	
	go s.updateRiskRollup(commitment.CustomerAlias)
	
	return nil
}

func (s *salesCommitmentService) GetOverdueCommitments() ([]models.SalesCommitment, error) {
	return s.commitmentRepo.GetOverdueCommitments()
}

func (s *salesCommitmentService) GetHighImpactOverdue() ([]models.SalesCommitment, error) {
	return s.commitmentRepo.GetHighImpactOverdue()
}

func (s *salesCommitmentService) updateRiskRollup(customerAlias string) {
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
