package repository

import (
	"time"

	"github.com/example/sales-commitment-api/src/internal/models"
	"gorm.io/gorm"
)

type ReminderScheduleRepository interface {
	Create(reminder *models.ReminderSchedule) error
	GetByID(id uint) (*models.ReminderSchedule, error)
	GetByScheduleNo(scheduleNo string) (*models.ReminderSchedule, error)
	Update(reminder *models.ReminderSchedule) error
	Delete(id uint) error
	List(offset, limit int) ([]models.ReminderSchedule, int64, error)
	GetByCommitmentID(commitmentID uint) ([]models.ReminderSchedule, error)
	GetByCommitmentNo(commitmentNo string) ([]models.ReminderSchedule, error)
	GetPendingReminders() ([]models.ReminderSchedule, error)
	GetUnsentRemindersBefore(date time.Time) ([]models.ReminderSchedule, error)
	DeleteByCommitmentID(commitmentID uint) error
}

type reminderScheduleRepository struct {
	db *gorm.DB
}

func NewReminderScheduleRepository(db *gorm.DB) ReminderScheduleRepository {
	return &reminderScheduleRepository{db: db}
}

func (r *reminderScheduleRepository) Create(reminder *models.ReminderSchedule) error {
	return r.db.Create(reminder).Error
}

func (r *reminderScheduleRepository) GetByID(id uint) (*models.ReminderSchedule, error) {
	var reminder models.ReminderSchedule
	err := r.db.First(&reminder, id).Error
	if err != nil {
		return nil, err
	}
	return &reminder, nil
}

func (r *reminderScheduleRepository) GetByScheduleNo(scheduleNo string) (*models.ReminderSchedule, error) {
	var reminder models.ReminderSchedule
	err := r.db.Where("schedule_no = ?", scheduleNo).First(&reminder).Error
	if err != nil {
		return nil, err
	}
	return &reminder, nil
}

func (r *reminderScheduleRepository) Update(reminder *models.ReminderSchedule) error {
	return r.db.Save(reminder).Error
}

func (r *reminderScheduleRepository) Delete(id uint) error {
	return r.db.Delete(&models.ReminderSchedule{}, id).Error
}

func (r *reminderScheduleRepository) List(offset, limit int) ([]models.ReminderSchedule, int64, error) {
	var reminders []models.ReminderSchedule
	var total int64
	r.db.Model(&models.ReminderSchedule{}).Count(&total)
	err := r.db.Offset(offset).Limit(limit).Find(&reminders).Error
	return reminders, total, err
}

func (r *reminderScheduleRepository) GetByCommitmentID(commitmentID uint) ([]models.ReminderSchedule, error) {
	var reminders []models.ReminderSchedule
	err := r.db.Where("commitment_id = ?", commitmentID).Find(&reminders).Error
	return reminders, err
}

func (r *reminderScheduleRepository) GetByCommitmentNo(commitmentNo string) ([]models.ReminderSchedule, error) {
	var reminders []models.ReminderSchedule
	err := r.db.Where("commitment_no = ?", commitmentNo).Find(&reminders).Error
	return reminders, err
}

func (r *reminderScheduleRepository) GetPendingReminders() ([]models.ReminderSchedule, error) {
	var reminders []models.ReminderSchedule
	err := r.db.Where("sent_flag = ?", false).Find(&reminders).Error
	return reminders, err
}

func (r *reminderScheduleRepository) GetUnsentRemindersBefore(date time.Time) ([]models.ReminderSchedule, error) {
	var reminders []models.ReminderSchedule
	err := r.db.Where("remind_at <= ? AND sent_flag = ?", date, false).Find(&reminders).Error
	return reminders, err
}

func (r *reminderScheduleRepository) DeleteByCommitmentID(commitmentID uint) error {
	return r.db.Where("commitment_id = ?", commitmentID).Delete(&models.ReminderSchedule{}).Error
}
