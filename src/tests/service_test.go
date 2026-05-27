package tests

import (
	"errors"
	"testing"
	"time"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/example/sales-commitment-api/src/internal/repository"
	"github.com/example/sales-commitment-api/src/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockSalesCommitmentRepository struct {
	mock.Mock
}

func (m *MockSalesCommitmentRepository) Create(commitment *models.SalesCommitment) error {
	args := m.Called(commitment)
	return args.Error(0)
}

func (m *MockSalesCommitmentRepository) GetByID(id uint) (*models.SalesCommitment, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.SalesCommitment), args.Error(1)
}

func (m *MockSalesCommitmentRepository) GetByCommitmentNo(commitmentNo string) (*models.SalesCommitment, error) {
	args := m.Called(commitmentNo)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.SalesCommitment), args.Error(1)
}

func (m *MockSalesCommitmentRepository) Update(commitment *models.SalesCommitment) error {
	args := m.Called(commitment)
	return args.Error(0)
}

func (m *MockSalesCommitmentRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockSalesCommitmentRepository) List(offset, limit int) ([]models.SalesCommitment, int64, error) {
	args := m.Called(offset, limit)
	return args.Get(0).([]models.SalesCommitment), args.Get(1).(int64), args.Error(2)
}

func (m *MockSalesCommitmentRepository) GetOverdueCommitments() ([]models.SalesCommitment, error) {
	args := m.Called()
	return args.Get(0).([]models.SalesCommitment), args.Error(1)
}

func (m *MockSalesCommitmentRepository) GetHighImpactOverdue() ([]models.SalesCommitment, error) {
	args := m.Called()
	return args.Get(0).([]models.SalesCommitment), args.Error(1)
}

func (m *MockSalesCommitmentRepository) GetByCustomerAlias(customerAlias string) ([]models.SalesCommitment, error) {
	args := m.Called(customerAlias)
	return args.Get(0).([]models.SalesCommitment), args.Error(1)
}

func (m *MockSalesCommitmentRepository) GetOpenCommitments() ([]models.SalesCommitment, error) {
	args := m.Called()
	return args.Get(0).([]models.SalesCommitment), args.Error(1)
}

func (m *MockSalesCommitmentRepository) GetCommitmentsDueBefore(date time.Time) ([]models.SalesCommitment, error) {
	args := m.Called(date)
	return args.Get(0).([]models.SalesCommitment), args.Error(1)
}

type MockFulfillmentProofRepository struct {
	mock.Mock
}

func (m *MockFulfillmentProofRepository) Create(proof *models.FulfillmentProof) error {
	args := m.Called(proof)
	return args.Error(0)
}

func (m *MockFulfillmentProofRepository) GetByID(id uint) (*models.FulfillmentProof, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.FulfillmentProof), args.Error(1)
}

func (m *MockFulfillmentProofRepository) GetByProofNo(proofNo string) (*models.FulfillmentProof, error) {
	args := m.Called(proofNo)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.FulfillmentProof), args.Error(1)
}

func (m *MockFulfillmentProofRepository) Update(proof *models.FulfillmentProof) error {
	args := m.Called(proof)
	return args.Error(0)
}

func (m *MockFulfillmentProofRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockFulfillmentProofRepository) List(offset, limit int) ([]models.FulfillmentProof, int64, error) {
	args := m.Called(offset, limit)
	return args.Get(0).([]models.FulfillmentProof), args.Get(1).(int64), args.Error(2)
}

func (m *MockFulfillmentProofRepository) GetByCommitmentID(commitmentID uint) ([]models.FulfillmentProof, error) {
	args := m.Called(commitmentID)
	return args.Get(0).([]models.FulfillmentProof), args.Error(1)
}

func (m *MockFulfillmentProofRepository) GetByCommitmentNo(commitmentNo string) ([]models.FulfillmentProof, error) {
	args := m.Called(commitmentNo)
	return args.Get(0).([]models.FulfillmentProof), args.Error(1)
}

func (m *MockFulfillmentProofRepository) GetAcknowledgedByCommitmentID(commitmentID uint) ([]models.FulfillmentProof, error) {
	args := m.Called(commitmentID)
	return args.Get(0).([]models.FulfillmentProof), args.Error(1)
}

func TestCloseCommitment_WithoutAcknowledgedProof(t *testing.T) {
	mockCommitmentRepo := new(MockSalesCommitmentRepository)
	mockProofRepo := new(MockFulfillmentProofRepository)
	mockReminderRepo := new(MockReminderScheduleRepository)
	mockEscalationRepo := new(MockEscalationCaseRepository)
	mockRollupRepo := new(MockRiskRollupRepository)
	
	svc := service.NewSalesCommitmentService(
		mockCommitmentRepo,
		mockProofRepo,
		mockReminderRepo,
		mockEscalationRepo,
		mockRollupRepo,
		3,
	)
	
	commitment := &models.SalesCommitment{
		ID:            1,
		CommitmentNo:  "SC-TEST-001",
		CustomerAlias: "测试客户",
		Status:        "open",
	}
	
	proofs := []models.FulfillmentProof{
		{
			ID:                   1,
			CommitmentID:         1,
			CustomerAcknowledged: false,
		},
	}
	
	mockCommitmentRepo.On("GetByCommitmentNo", "SC-TEST-001").Return(commitment, nil)
	mockProofRepo.On("GetByCommitmentID", uint(1)).Return(proofs, nil)
	
	err := svc.CloseCommitment("SC-TEST-001")
	
	assert.Error(t, err)
	assert.Equal(t, "无法关闭承诺：没有客户确认的证据", err.Error())
	mockCommitmentRepo.AssertExpectations(t)
	mockProofRepo.AssertExpectations(t)
}

func TestCloseCommitment_WithAcknowledgedProof(t *testing.T) {
	mockCommitmentRepo := new(MockSalesCommitmentRepository)
	mockProofRepo := new(MockFulfillmentProofRepository)
	mockReminderRepo := new(MockReminderScheduleRepository)
	mockEscalationRepo := new(MockEscalationCaseRepository)
	mockRollupRepo := new(MockRiskRollupRepository)
	
	svc := service.NewSalesCommitmentService(
		mockCommitmentRepo,
		mockProofRepo,
		mockReminderRepo,
		mockEscalationRepo,
		mockRollupRepo,
		3,
	)
	
	commitment := &models.SalesCommitment{
		ID:            1,
		CommitmentNo:  "SC-TEST-001",
		CustomerAlias: "测试客户",
		Status:        "open",
	}
	
	proofs := []models.FulfillmentProof{
		{
			ID:                   1,
			CommitmentID:         1,
			CustomerAcknowledged: true,
		},
	}
	
	mockCommitmentRepo.On("GetByCommitmentNo", "SC-TEST-001").Return(commitment, nil)
	mockProofRepo.On("GetByCommitmentID", uint(1)).Return(proofs, nil)
	mockCommitmentRepo.On("Update", commitment).Return(nil)
	mockCommitmentRepo.On("GetByCustomerAlias", "测试客户").Return([]models.SalesCommitment{}, nil)
	mockRollupRepo.On("GetByCustomerAlias", "测试客户").Return(nil, errors.New("not found"))
	mockRollupRepo.On("Create", mock.Anything).Return(nil)
	
	err := svc.CloseCommitment("SC-TEST-001")
	
	assert.NoError(t, err)
	assert.Equal(t, "closed", commitment.Status)
	mockCommitmentRepo.AssertExpectations(t)
	mockProofRepo.AssertExpectations(t)
}

type MockReminderScheduleRepository struct {
	mock.Mock
}

func (m *MockReminderScheduleRepository) Create(reminder *models.ReminderSchedule) error {
	args := m.Called(reminder)
	return args.Error(0)
}

func (m *MockReminderScheduleRepository) GetByID(id uint) (*models.ReminderSchedule, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ReminderSchedule), args.Error(1)
}

func (m *MockReminderScheduleRepository) GetByScheduleNo(scheduleNo string) (*models.ReminderSchedule, error) {
	args := m.Called(scheduleNo)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ReminderSchedule), args.Error(1)
}

func (m *MockReminderScheduleRepository) Update(reminder *models.ReminderSchedule) error {
	args := m.Called(reminder)
	return args.Error(0)
}

func (m *MockReminderScheduleRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockReminderScheduleRepository) List(offset, limit int) ([]models.ReminderSchedule, int64, error) {
	args := m.Called(offset, limit)
	return args.Get(0).([]models.ReminderSchedule), args.Get(1).(int64), args.Error(2)
}

func (m *MockReminderScheduleRepository) GetByCommitmentID(commitmentID uint) ([]models.ReminderSchedule, error) {
	args := m.Called(commitmentID)
	return args.Get(0).([]models.ReminderSchedule), args.Error(1)
}

func (m *MockReminderScheduleRepository) GetByCommitmentNo(commitmentNo string) ([]models.ReminderSchedule, error) {
	args := m.Called(commitmentNo)
	return args.Get(0).([]models.ReminderSchedule), args.Error(1)
}

func (m *MockReminderScheduleRepository) GetPendingReminders() ([]models.ReminderSchedule, error) {
	args := m.Called()
	return args.Get(0).([]models.ReminderSchedule), args.Error(1)
}

func (m *MockReminderScheduleRepository) GetUnsentRemindersBefore(date time.Time) ([]models.ReminderSchedule, error) {
	args := m.Called(date)
	return args.Get(0).([]models.ReminderSchedule), args.Error(1)
}

func (m *MockReminderScheduleRepository) DeleteByCommitmentID(commitmentID uint) error {
	args := m.Called(commitmentID)
	return args.Error(0)
}

type MockEscalationCaseRepository struct {
	mock.Mock
}

func (m *MockEscalationCaseRepository) Create(escalation *models.EscalationCase) error {
	args := m.Called(escalation)
	return args.Error(0)
}

func (m *MockEscalationCaseRepository) GetByID(id uint) (*models.EscalationCase, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.EscalationCase), args.Error(1)
}

func (m *MockEscalationCaseRepository) GetByCaseNo(caseNo string) (*models.EscalationCase, error) {
	args := m.Called(caseNo)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.EscalationCase), args.Error(1)
}

func (m *MockEscalationCaseRepository) Update(escalation *models.EscalationCase) error {
	args := m.Called(escalation)
	return args.Error(0)
}

func (m *MockEscalationCaseRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockEscalationCaseRepository) List(offset, limit int) ([]models.EscalationCase, int64, error) {
	args := m.Called(offset, limit)
	return args.Get(0).([]models.EscalationCase), args.Get(1).(int64), args.Error(2)
}

func (m *MockEscalationCaseRepository) GetByCommitmentID(commitmentID uint) ([]models.EscalationCase, error) {
	args := m.Called(commitmentID)
	return args.Get(0).([]models.EscalationCase), args.Error(1)
}

func (m *MockEscalationCaseRepository) GetByCommitmentNo(commitmentNo string) ([]models.EscalationCase, error) {
	args := m.Called(commitmentNo)
	return args.Get(0).([]models.EscalationCase), args.Error(1)
}

func (m *MockEscalationCaseRepository) GetOpenByCommitmentID(commitmentID uint) ([]models.EscalationCase, error) {
	args := m.Called(commitmentID)
	return args.Get(0).([]models.EscalationCase), args.Error(1)
}

func (m *MockEscalationCaseRepository) GetOpenEscalations() ([]models.EscalationCase, error) {
	args := m.Called()
	return args.Get(0).([]models.EscalationCase), args.Error(1)
}

type MockRiskRollupRepository struct {
	mock.Mock
}

func (m *MockRiskRollupRepository) Create(rollup *models.RiskRollup) error {
	args := m.Called(rollup)
	return args.Error(0)
}

func (m *MockRiskRollupRepository) GetByID(id uint) (*models.RiskRollup, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.RiskRollup), args.Error(1)
}

func (m *MockRiskRollupRepository) GetByRollupNo(rollupNo string) (*models.RiskRollup, error) {
	args := m.Called(rollupNo)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.RiskRollup), args.Error(1)
}

func (m *MockRiskRollupRepository) Update(rollup *models.RiskRollup) error {
	args := m.Called(rollup)
	return args.Error(0)
}

func (m *MockRiskRollupRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockRiskRollupRepository) List(offset, limit int) ([]models.RiskRollup, int64, error) {
	args := m.Called(offset, limit)
	return args.Get(0).([]models.RiskRollup), args.Get(1).(int64), args.Error(2)
}

func (m *MockRiskRollupRepository) GetByCustomerAlias(customerAlias string) (*models.RiskRollup, error) {
	args := m.Called(customerAlias)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.RiskRollup), args.Error(1)
}

func (m *MockRiskRollupRepository) DeleteByCustomerAlias(customerAlias string) error {
	args := m.Called(customerAlias)
	return args.Error(0)
}

func (m *MockRiskRollupRepository) GetAll() ([]models.RiskRollup, error) {
	args := m.Called()
	return args.Get(0).([]models.RiskRollup), args.Error(1)
}

var _ repository.SalesCommitmentRepository = (*MockSalesCommitmentRepository)(nil)
var _ repository.FulfillmentProofRepository = (*MockFulfillmentProofRepository)(nil)
var _ repository.ReminderScheduleRepository = (*MockReminderScheduleRepository)(nil)
var _ repository.EscalationCaseRepository = (*MockEscalationCaseRepository)(nil)
var _ repository.RiskRollupRepository = (*MockRiskRollupRepository)(nil)
