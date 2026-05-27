package service

import (
	"time"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/example/sales-commitment-api/src/internal/repository"
)

type DueCalculationService interface {
	CheckOverdueCommitments() error
	ProcessReminders() error
	SeedData() error
}

type dueCalculationService struct {
	commitmentRepo repository.SalesCommitmentRepository
	reminderRepo   repository.ReminderScheduleRepository
	escalationRepo repository.EscalationCaseRepository
	rollupRepo     repository.RiskRollupRepository
	proofRepo      repository.FulfillmentProofRepository
	deferralRepo   repository.DeferralRequestRepository
	escalationSvc  EscalationCaseService
	rollupSvc      RiskRollupService
}

func NewDueCalculationService(
	commitmentRepo repository.SalesCommitmentRepository,
	reminderRepo repository.ReminderScheduleRepository,
	escalationRepo repository.EscalationCaseRepository,
	rollupRepo repository.RiskRollupRepository,
	proofRepo repository.FulfillmentProofRepository,
	deferralRepo repository.DeferralRequestRepository,
	escalationSvc EscalationCaseService,
	rollupSvc RiskRollupService,
) DueCalculationService {
	return &dueCalculationService{
		commitmentRepo: commitmentRepo,
		reminderRepo:   reminderRepo,
		escalationRepo: escalationRepo,
		rollupRepo:     rollupRepo,
		proofRepo:      proofRepo,
		deferralRepo:   deferralRepo,
		escalationSvc:  escalationSvc,
		rollupSvc:      rollupSvc,
	}
}

func (s *dueCalculationService) CheckOverdueCommitments() error {
	commitments, err := s.commitmentRepo.GetHighImpactOverdue()
	if err != nil {
		return err
	}
	
	for _, commitment := range commitments {
		s.escalationSvc.CreateEscalationForHighImpactOverdue(commitment.CommitmentNo)
	}
	
	return s.rollupSvc.RecalculateAllRollups()
}

func (s *dueCalculationService) ProcessReminders() error {
	reminders, err := s.reminderRepo.GetUnsentRemindersBefore(time.Now())
	if err != nil {
		return err
	}
	
	for _, reminder := range reminders {
		reminder.SentFlag = true
		now := time.Now()
		reminder.AcknowledgedAt = &now
		s.reminderRepo.Update(&reminder)
	}
	
	return nil
}

func (s *dueCalculationService) SeedData() error {
	now := time.Now()
	
	commitments := []models.SalesCommitment{
		{
			CommitmentNo:   "SC-DEMO-001",
			CustomerAlias:  "客户A",
			OpportunityNo:  "OPP-001",
			CommitmentKind: "产品交付",
			PromisedBy:     "张三",
			PromisedAt:     now,
			DueAt:          now.AddDate(0, 0, 5),
			ImpactLevel:    "high",
			Status:         "open",
		},
		{
			CommitmentNo:   "SC-DEMO-002",
			CustomerAlias:  "客户B",
			OpportunityNo:  "OPP-002",
			CommitmentKind: "技术支持",
			PromisedBy:     "李四",
			PromisedAt:     now,
			DueAt:          now.AddDate(0, 0, -1),
			ImpactLevel:    "high",
			Status:         "open",
		},
		{
			CommitmentNo:   "SC-DEMO-003",
			CustomerAlias:  "客户A",
			OpportunityNo:  "OPP-003",
			CommitmentKind: "培训服务",
			PromisedBy:     "王五",
			PromisedAt:     now,
			DueAt:          now.AddDate(0, 0, 10),
			ImpactLevel:    "medium",
			Status:         "open",
		},
	}
	
	for i := range commitments {
		s.commitmentRepo.Create(&commitments[i])
	}
	
	proofs := []models.FulfillmentProof{
		{
			ProofNo:              "FP-DEMO-001",
			CommitmentID:         commitments[0].ID,
			CommitmentNo:         commitments[0].CommitmentNo,
			ProofChannel:         "邮件",
			CustomerAcknowledged: true,
			ProvidedAt:           now,
			ProofSummary:         "产品已交付并确认",
		},
		{
			ProofNo:              "FP-DEMO-002",
			CommitmentID:         commitments[1].ID,
			CommitmentNo:         commitments[1].CommitmentNo,
			ProofChannel:         "电话",
			CustomerAcknowledged: false,
			ProvidedAt:           now,
			ProofSummary:         "技术支持已提供，等待确认",
		},
	}
	
	for i := range proofs {
		s.proofRepo.Create(&proofs[i])
	}
	
	reminders := []models.ReminderSchedule{
		{
			ScheduleNo:     "RM-DEMO-001",
			CommitmentID:   commitments[0].ID,
			CommitmentNo:   commitments[0].CommitmentNo,
			RemindAt:       commitments[0].DueAt.AddDate(0, 0, -3),
			ReminderReason: "承诺即将到期",
			SentFlag:       false,
		},
		{
			ScheduleNo:     "RM-DEMO-002",
			CommitmentID:   commitments[1].ID,
			CommitmentNo:   commitments[1].CommitmentNo,
			RemindAt:       commitments[1].DueAt.AddDate(0, 0, -3),
			ReminderReason: "承诺已逾期",
			SentFlag:       true,
		},
	}
	
	for i := range reminders {
		s.reminderRepo.Create(&reminders[i])
	}
	
	escalations := []models.EscalationCase{
		{
			CaseNo:          "EC-DEMO-001",
			CommitmentID:    commitments[1].ID,
			CommitmentNo:    commitments[1].CommitmentNo,
			EscalationLevel: 1,
			TriggeredByRule: "高影响承诺逾期自动升级",
			OwnerManager:    "赵六",
			Status:          "open",
		},
	}
	
	for i := range escalations {
		s.escalationRepo.Create(&escalations[i])
	}
	
	return s.rollupSvc.RecalculateAllRollups()
}
