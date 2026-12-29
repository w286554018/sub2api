//go:build integration

package repository

import (
	"context"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// Exercise the same durable journal and foreground delivery as applyDurableUsageBilling.
// A failed delivery must leave the staged event available for recovery.
func deliverIntegrationUsage(ctx context.Context, repo *usageBillingRepository, cmd *service.UsageBillingCommand, usage *service.UsageLog) (*service.UsageBillingRecovery, error) {
	if err := repo.StageUsageBilling(ctx, cmd, usage); err != nil {
		return nil, err
	}
	return repo.ApplyStagedUsageBilling(ctx, service.UsageBillingEventKey{RequestID: cmd.RequestID, APIKeyID: cmd.APIKeyID})
}
