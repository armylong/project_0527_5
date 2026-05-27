package tests

import (
	"testing"
	"time"

	"github.com/example/sales-commitment-api/src/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestSalesCommitment_IsOverdue(t *testing.T) {
	tests := []struct {
		name     string
		dueAt    time.Time
		expected bool
	}{
		{
			name:     "承诺未到期",
			dueAt:    time.Now().Add(24 * time.Hour),
			expected: false,
		},
		{
			name:     "承诺已逾期",
			dueAt:    time.Now().Add(-24 * time.Hour),
			expected: true,
		},
		{
			name:     "承诺刚好到期",
			dueAt:    time.Now(),
			expected: false,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commitment := models.SalesCommitment{
				DueAt: tt.dueAt,
			}
			result := commitment.IsOverdue()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSalesCommitment_IsHighImpact(t *testing.T) {
	tests := []struct {
		name        string
		impactLevel string
		expected    bool
	}{
		{
			name:        "高影响",
			impactLevel: "high",
			expected:    true,
		},
		{
			name:        "中等影响",
			impactLevel: "medium",
			expected:    false,
		},
		{
			name:        "低影响",
			impactLevel: "low",
			expected:    false,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commitment := models.SalesCommitment{
				ImpactLevel: tt.impactLevel,
			}
			result := commitment.IsHighImpact()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSalesCommitment_CanClose(t *testing.T) {
	tests := []struct {
		name     string
		proofs   []models.FulfillmentProof
		expected bool
	}{
		{
			name: "有客户确认的证据",
			proofs: []models.FulfillmentProof{
				{CustomerAcknowledged: true},
			},
			expected: true,
		},
		{
			name: "没有客户确认的证据",
			proofs: []models.FulfillmentProof{
				{CustomerAcknowledged: false},
			},
			expected: false,
		},
		{
			name:     "没有证据",
			proofs:   []models.FulfillmentProof{},
			expected: false,
		},
		{
			name: "有多个证据其中一个确认",
			proofs: []models.FulfillmentProof{
				{CustomerAcknowledged: false},
				{CustomerAcknowledged: true},
				{CustomerAcknowledged: false},
			},
			expected: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commitment := models.SalesCommitment{
				Proofs: tt.proofs,
			}
			result := commitment.CanClose()
			assert.Equal(t, tt.expected, result)
		})
	}
}
