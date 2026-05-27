package service

import (
	"time"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/example/sales-commitment-api/src/internal/repository"
)

type DeferralRequestService interface {
	CreateDeferral(deferral *models.DeferralRequest) error
	GetDeferralByID(id uint) (*models.DeferralRequest, error)
	GetDeferralByNo(requestNo string) (*models.DeferralRequest, error)
	UpdateDeferral(deferral *models.DeferralRequest) error
	DeleteDeferral(id uint) error
	ListDeferrals(offset, limit int) ([]models.DeferralRequest, int64, error)
	GetDeferralsByCommitmentNo(commitmentNo string) ([]models.DeferralRequest, error)
	ApproveDeferral(requestNo string) error
	RejectDeferral(requestNo string) error
}

type deferralRequestService struct {
	deferralRepo   repository.DeferralRequestRepository
	commitmentRepo repository.SalesCommitmentRepository
	reminderSvc    ReminderScheduleService
	escalationSvc  EscalationCaseService
}

func NewDeferralRequestService(
	deferralRepo repository.DeferralRequestRepository,
	commitmentRepo repository.SalesCommitmentRepository,
	reminderSvc ReminderScheduleService,
	escalationSvc EscalationCaseService,
) DeferralRequestService {
	return &deferralRequestService{
		deferralRepo:   deferralRepo,
		commitmentRepo: commitmentRepo,
		reminderSvc:    reminderSvc,
		escalationSvc:  escalationSvc,
	}
}

func (s *deferralRequestService) CreateDeferral(deferral *models.DeferralRequest) error {
	commitment, err := s.commitmentRepo.GetByCommitmentNo(deferral.CommitmentNo)
	if err != nil {
		return err
	}
	
	deferral.CommitmentID = commitment.ID
	deferral.OldDueAt = commitment.DueAt
	deferral.Status = "pending"
	
	return s.deferralRepo.Create(deferral)
}

func (s *deferralRequestService) GetDeferralByID(id uint) (*models.DeferralRequest, error) {
	return s.deferralRepo.GetByID(id)
}

func (s *deferralRequestService) GetDeferralByNo(requestNo string) (*models.DeferralRequest, error) {
	return s.deferralRepo.GetByRequestNo(requestNo)
}

func (s *deferralRequestService) UpdateDeferral(deferral *models.DeferralRequest) error {
	return s.deferralRepo.Update(deferral)
}

func (s *deferralRequestService) DeleteDeferral(id uint) error {
	return s.deferralRepo.Delete(id)
}

func (s *deferralRequestService) ListDeferrals(offset, limit int) ([]models.DeferralRequest, int64, error) {
	return s.deferralRepo.List(offset, limit)
}

func (s *deferralRequestService) GetDeferralsByCommitmentNo(commitmentNo string) ([]models.DeferralRequest, error) {
	return s.deferralRepo.GetByCommitmentNo(commitmentNo)
}

func (s *deferralRequestService) ApproveDeferral(requestNo string) error {
	deferral, err := s.deferralRepo.GetByRequestNo(requestNo)
	if err != nil {
		return err
	}
	
	commitment, err := s.commitmentRepo.GetByCommitmentNo(deferral.CommitmentNo)
	if err != nil {
		return err
	}
	
	now := time.Now()
	deferral.Status = "approved"
	deferral.ApprovedAt = &now
	
	if err := s.deferralRepo.Update(deferral); err != nil {
		return err
	}
	
	commitment.DueAt = deferral.RequestedDueAt
	commitment.DeferralCount++
	
	if err := s.commitmentRepo.Update(commitment); err != nil {
		return err
	}
	
	if err := s.reminderSvc.RescheduleRemindersForDeferral(deferral.CommitmentNo, deferral.RequestedDueAt); err != nil {
		return err
	}
	
	if commitment.DeferralCount > 2 {
		escalations, err := s.escalationSvc.GetEscalationsByCommitmentNo(deferral.CommitmentNo)
		if err == nil {
			for _, esc := range escalations {
				if esc.IsOpen() {
					esc.EscalationLevel++
					s.escalationSvc.UpdateEscalation(&esc)
				}
			}
		}
	}
	
	return nil
}

func (s *deferralRequestService) RejectDeferral(requestNo string) error {
	deferral, err := s.deferralRepo.GetByRequestNo(requestNo)
	if err != nil {
		return err
	}
	
	deferral.Status = "rejected"
	return s.deferralRepo.Update(deferral)
}
