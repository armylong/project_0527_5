package tests

import (
	"testing"
	"time"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/example/sales-commitment-api/src/internal/repository"
	"github.com/example/sales-commitment-api/src/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockDeferralRequestRepository struct {
	mock.Mock
}

func (m *MockDeferralRequestRepository) Create(deferral *models.DeferralRequest) error {
	args := m.Called(deferral)
	return args.Error(0)
}

func (m *MockDeferralRequestRepository) GetByID(id uint) (*models.DeferralRequest, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.DeferralRequest), args.Error(1)
}

func (m *MockDeferralRequestRepository) GetByRequestNo(requestNo string) (*models.DeferralRequest, error) {
	args := m.Called(requestNo)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.DeferralRequest), args.Error(1)
}

func (m *MockDeferralRequestRepository) Update(deferral *models.DeferralRequest) error {
	args := m.Called(deferral)
	return args.Error(0)
}

func (m *MockDeferralRequestRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockDeferralRequestRepository) List(offset, limit int) ([]models.DeferralRequest, int64, error) {
	args := m.Called(offset, limit)
	return args.Get(0).([]models.DeferralRequest), args.Get(1).(int64), args.Error(2)
}

func (m *MockDeferralRequestRepository) GetByCommitmentID(commitmentID uint) ([]models.DeferralRequest, error) {
	args := m.Called(commitmentID)
	return args.Get(0).([]models.DeferralRequest), args.Error(1)
}

func (m *MockDeferralRequestRepository) GetByCommitmentNo(commitmentNo string) ([]models.DeferralRequest, error) {
	args := m.Called(commitmentNo)
	return args.Get(0).([]models.DeferralRequest), args.Error(1)
}

func (m *MockDeferralRequestRepository) GetApprovedByCommitmentID(commitmentID uint) ([]models.DeferralRequest, error) {
	args := m.Called(commitmentID)
	return args.Get(0).([]models.DeferralRequest), args.Error(1)
}

func (m *MockDeferralRequestRepository) CountApprovedByCommitmentID(commitmentID uint) (int64, error) {
	args := m.Called(commitmentID)
	return args.Get(0).(int64), args.Error(1)
}

var _ repository.DeferralRequestRepository = (*MockDeferralRequestRepository)(nil)

func TestApproveDeferral_RescheduleReminders(t *testing.T) {
	mockDeferralRepo := new(MockDeferralRequestRepository)
	mockCommitmentRepo := new(MockSalesCommitmentRepository)
	mockReminderRepo := new(MockReminderScheduleRepository)
	mockEscalationRepo := new(MockEscalationCaseRepository)
	
	reminderSvc := service.NewReminderScheduleService(mockReminderRepo, mockCommitmentRepo, 3)
	escalationSvc := service.NewEscalationCaseService(mockEscalationRepo, mockCommitmentRepo)
	
	svc := service.NewDeferralRequestService(
		mockDeferralRepo,
		mockCommitmentRepo,
		reminderSvc,
		escalationSvc,
	)
	
	now := time.Now()
	newDueAt := now.Add(7 * 24 * time.Hour)
	
	commitment := &models.SalesCommitment{
		ID:            1,
		CommitmentNo:  "SC-TEST-001",
		CustomerAlias: "测试客户",
		DueAt:         now,
		DeferralCount: 0,
	}
	
	deferral := &models.DeferralRequest{
		ID:              1,
		RequestNo:       "DR-TEST-001",
		CommitmentID:    1,
		CommitmentNo:    "SC-TEST-001",
		OldDueAt:        now,
		RequestedDueAt:  newDueAt,
		Status:          "pending",
	}
	
	mockDeferralRepo.On("GetByRequestNo", "DR-TEST-001").Return(deferral, nil)
	mockCommitmentRepo.On("GetByCommitmentNo", "SC-TEST-001").Return(commitment, nil)
	mockDeferralRepo.On("Update", deferral).Return(nil)
	mockCommitmentRepo.On("Update", commitment).Return(nil)
	mockReminderRepo.On("DeleteByCommitmentID", uint(1)).Return(nil)
	mockReminderRepo.On("Create", mock.Anything).Return(nil)
	mockEscalationRepo.On("GetByCommitmentNo", "SC-TEST-001").Return([]models.EscalationCase{}, nil)
	
	err := svc.ApproveDeferral("DR-TEST-001")
	
	assert.NoError(t, err)
	assert.Equal(t, "approved", deferral.Status)
	assert.NotNil(t, deferral.ApprovedAt)
	assert.Equal(t, newDueAt, commitment.DueAt)
	assert.Equal(t, 1, commitment.DeferralCount)
	
	mockDeferralRepo.AssertExpectations(t)
	mockCommitmentRepo.AssertExpectations(t)
	mockReminderRepo.AssertExpectations(t)
}

func TestApproveDeferral_EscalationLevelIncrease(t *testing.T) {
	mockDeferralRepo := new(MockDeferralRequestRepository)
	mockCommitmentRepo := new(MockSalesCommitmentRepository)
	mockReminderRepo := new(MockReminderScheduleRepository)
	mockEscalationRepo := new(MockEscalationCaseRepository)
	
	reminderSvc := service.NewReminderScheduleService(mockReminderRepo, mockCommitmentRepo, 3)
	escalationSvc := service.NewEscalationCaseService(mockEscalationRepo, mockCommitmentRepo)
	
	svc := service.NewDeferralRequestService(
		mockDeferralRepo,
		mockCommitmentRepo,
		reminderSvc,
		escalationSvc,
	)
	
	now := time.Now()
	newDueAt := now.Add(7 * 24 * time.Hour)
	
	commitment := &models.SalesCommitment{
		ID:            1,
		CommitmentNo:  "SC-TEST-001",
		CustomerAlias: "测试客户",
		DueAt:         now,
		DeferralCount: 2,
	}
	
	deferral := &models.DeferralRequest{
		ID:              1,
		RequestNo:       "DR-TEST-001",
		CommitmentID:    1,
		CommitmentNo:    "SC-TEST-001",
		OldDueAt:        now,
		RequestedDueAt:  newDueAt,
		Status:          "pending",
	}
	
	escalation := models.EscalationCase{
		ID:              1,
		CaseNo:          "EC-TEST-001",
		CommitmentID:    1,
		CommitmentNo:    "SC-TEST-001",
		EscalationLevel: 1,
		Status:          "open",
	}
	
	mockDeferralRepo.On("GetByRequestNo", "DR-TEST-001").Return(deferral, nil)
	mockCommitmentRepo.On("GetByCommitmentNo", "SC-TEST-001").Return(commitment, nil)
	mockDeferralRepo.On("Update", deferral).Return(nil)
	mockCommitmentRepo.On("Update", commitment).Return(nil)
	mockReminderRepo.On("DeleteByCommitmentID", uint(1)).Return(nil)
	mockReminderRepo.On("Create", mock.Anything).Return(nil)
	mockEscalationRepo.On("GetByCommitmentNo", "SC-TEST-001").Return([]models.EscalationCase{escalation}, nil)
	mockEscalationRepo.On("Update", mock.Anything).Return(nil)
	
	err := svc.ApproveDeferral("DR-TEST-001")
	
	assert.NoError(t, err)
	assert.Equal(t, 3, commitment.DeferralCount)
	
	mockDeferralRepo.AssertExpectations(t)
	mockCommitmentRepo.AssertExpectations(t)
	mockReminderRepo.AssertExpectations(t)
	mockEscalationRepo.AssertExpectations(t)
}
