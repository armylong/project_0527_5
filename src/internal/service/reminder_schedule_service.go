package service

import (
	"time"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/example/sales-commitment-api/src/internal/repository"
)

type ReminderScheduleService interface {
	CreateReminder(reminder *models.ReminderSchedule) error
	GetReminderByID(id uint) (*models.ReminderSchedule, error)
	GetReminderByNo(scheduleNo string) (*models.ReminderSchedule, error)
	UpdateReminder(reminder *models.ReminderSchedule) error
	DeleteReminder(id uint) error
	ListReminders(offset, limit int) ([]models.ReminderSchedule, int64, error)
	GetRemindersByCommitmentNo(commitmentNo string) ([]models.ReminderSchedule, error)
	SendPendingReminders() error
	RescheduleRemindersForDeferral(commitmentNo string, newDueAt time.Time) error
}

type reminderScheduleService struct {
	reminderRepo   repository.ReminderScheduleRepository
	commitmentRepo repository.SalesCommitmentRepository
	advanceDays    int
}

func NewReminderScheduleService(
	reminderRepo repository.ReminderScheduleRepository,
	commitmentRepo repository.SalesCommitmentRepository,
	advanceDays int,
) ReminderScheduleService {
	return &reminderScheduleService{
		reminderRepo:   reminderRepo,
		commitmentRepo: commitmentRepo,
		advanceDays:    advanceDays,
	}
}

func (s *reminderScheduleService) CreateReminder(reminder *models.ReminderSchedule) error {
	commitment, err := s.commitmentRepo.GetByCommitmentNo(reminder.CommitmentNo)
	if err != nil {
		return err
	}
	
	reminder.CommitmentID = commitment.ID
	
	return s.reminderRepo.Create(reminder)
}

func (s *reminderScheduleService) GetReminderByID(id uint) (*models.ReminderSchedule, error) {
	return s.reminderRepo.GetByID(id)
}

func (s *reminderScheduleService) GetReminderByNo(scheduleNo string) (*models.ReminderSchedule, error) {
	return s.reminderRepo.GetByScheduleNo(scheduleNo)
}

func (s *reminderScheduleService) UpdateReminder(reminder *models.ReminderSchedule) error {
	return s.reminderRepo.Update(reminder)
}

func (s *reminderScheduleService) DeleteReminder(id uint) error {
	return s.reminderRepo.Delete(id)
}

func (s *reminderScheduleService) ListReminders(offset, limit int) ([]models.ReminderSchedule, int64, error) {
	return s.reminderRepo.List(offset, limit)
}

func (s *reminderScheduleService) GetRemindersByCommitmentNo(commitmentNo string) ([]models.ReminderSchedule, error) {
	return s.reminderRepo.GetByCommitmentNo(commitmentNo)
}

func (s *reminderScheduleService) SendPendingReminders() error {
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

func (s *reminderScheduleService) RescheduleRemindersForDeferral(commitmentNo string, newDueAt time.Time) error {
	commitment, err := s.commitmentRepo.GetByCommitmentNo(commitmentNo)
	if err != nil {
		return err
	}
	
	if err := s.reminderRepo.DeleteByCommitmentID(commitment.ID); err != nil {
		return err
	}
	
	remindAt := newDueAt.AddDate(0, 0, -s.advanceDays)
	reminder := &models.ReminderSchedule{
		CommitmentID:   commitment.ID,
		CommitmentNo:   commitmentNo,
		RemindAt:       remindAt,
		ReminderReason: "承诺延期后即将到期",
		SentFlag:       false,
	}
	
	return s.reminderRepo.Create(reminder)
}
