package tests

import (
	"testing"
	"time"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestHighImpactOverdue(t *testing.T) {
	now := time.Now()
	
	commitment := models.SalesCommitment{
		CommitmentNo:   "SC-TEST-001",
		CustomerAlias:  "测试客户",
		CommitmentKind: "产品交付",
		PromisedBy:     "张三",
		PromisedAt:     now,
		DueAt:          now.Add(-24 * time.Hour),
		ImpactLevel:    "high",
		Status:         "open",
	}
	
	assert.True(t, commitment.IsOverdue(), "承诺应该已逾期")
	assert.True(t, commitment.IsHighImpact(), "承诺应该是高影响")
}

func TestEscalationCreation(t *testing.T) {
	now := time.Now()
	
	escalation := models.EscalationCase{
		CaseNo:          "EC-TEST-001",
		CommitmentNo:    "SC-TEST-001",
		EscalationLevel: 1,
		TriggeredByRule: "高影响承诺逾期自动升级",
		OwnerManager:    "赵六",
		Status:          "open",
	}
	
	assert.True(t, escalation.IsOpen(), "升级案例应该是开启状态")
	assert.Equal(t, 1, escalation.EscalationLevel)
	
	now2 := time.Now()
	escalation.Status = "closed"
	escalation.ClosedAt = &now2
	
	assert.False(t, escalation.IsOpen(), "升级案例应该已关闭")
}

func TestDeferralRequestApproval(t *testing.T) {
	now := time.Now()
	
	deferral := models.DeferralRequest{
		RequestNo:      "DR-TEST-001",
		CommitmentNo:   "SC-TEST-001",
		OldDueAt:       now,
		RequestedDueAt: now.Add(7 * 24 * time.Hour),
		ReasonText:     "客户请求延期",
		Status:         "pending",
	}
	
	assert.False(t, deferral.IsApproved(), "延期请求应该未批准")
	
	approvedAt := time.Now()
	deferral.Status = "approved"
	deferral.ApprovedAt = &approvedAt
	
	assert.True(t, deferral.IsApproved(), "延期请求应该已批准")
}

func TestReminderScheduleCreation(t *testing.T) {
	now := time.Now()
	dueAt := now.Add(5 * 24 * time.Hour)
	advanceDays := 3
	
	remindAt := dueAt.AddDate(0, 0, -advanceDays)
	
	reminder := models.ReminderSchedule{
		ScheduleNo:     "RM-TEST-001",
		CommitmentNo:   "SC-TEST-001",
		RemindAt:       remindAt,
		ReminderReason: "承诺即将到期",
		SentFlag:       false,
	}
	
	expectedRemindAt := dueAt.AddDate(0, 0, -3)
	assert.Equal(t, expectedRemindAt.Day(), reminder.RemindAt.Day(), "提醒时间应该是到期前3天")
	assert.False(t, reminder.SentFlag, "提醒应该未发送")
}

func TestRiskRollupCalculation(t *testing.T) {
	now := time.Now()
	nextDue := now.Add(3 * 24 * time.Hour)
	
	rollup := models.RiskRollup{
		RollupNo:         "RR-TEST-001",
		CustomerAlias:    "测试客户",
		OverdueHighImpact: 2,
		OpenCommitments:  5,
		NextDueAt:        &nextDue,
		CalculatedAt:     now,
	}
	
	assert.Equal(t, 2, rollup.OverdueHighImpact, "应该有2个高影响逾期承诺")
	assert.Equal(t, 5, rollup.OpenCommitments, "应该有5个开放承诺")
	assert.NotNil(t, rollup.NextDueAt, "下一个到期时间应该存在")
}
