//go:build integration

package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestSiteSummaryTenantAndBilling(t *testing.T) {
	ctx := context.Background()
	tx := testEntTx(t)
	client := tx.Client()
	repo := newUsageLogRepositoryWithSQL(client, tx)
	viewer := mustCreateUser(t, client, &service.User{Username: "private@example.com", Role: service.RoleAdmin})
	peer := mustCreateUser(t, client, &service.User{Username: "peer"})
	regular := mustCreateUser(t, client, &service.User{Username: "regular"})
	foreign := mustCreateUser(t, client, &service.User{Username: "foreign"})
	_, err := tx.ExecContext(ctx, `WITH tenant AS (INSERT INTO subsites(owner_user_id,site_name) VALUES ($1,'test') RETURNING id)
 UPDATE users SET subsite_id=tenant.id FROM tenant WHERE users.id=$2`, viewer.ID, foreign.ID)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `INSERT INTO auto_credit_config(user_id,enabled,threshold,amount,cap) VALUES ($1,true,1,2,3),($2,false,1,2,3)`, viewer.ID, peer.ID)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `INSERT INTO settings(key,value) VALUES ($1,'true')`, fmt.Sprintf("billing.postpaid.%d", peer.ID))
	require.NoError(t, err)
	account := mustCreateAccount(t, client, &service.Account{Name: "summary-account"})
	start := time.Date(2026, 2, 1, 0, 0, 0, 0, service.SiteUsageLocation)
	end := start.AddDate(0, 0, 1)
	for index, record := range []struct {
		id     int64
		model  string
		cost   float64
		images int
		at     time.Time
	}{
		{viewer.ID, "Claude-sonnet", 1, 0, start},
		{viewer.ID, "gpt-image", 2, 4, start.Add(time.Hour)},
		{viewer.ID, "other", 3, 0, start.Add(2 * time.Hour)},
		{viewer.ID, "o3", 9, 10, end},
		{peer.ID, "gemini", 5, 2, start},
		{regular.ID, "openai/o4-mini", 4, 3, start},
		{regular.ID, "gpt-image", 0, 5, end},
		{foreign.ID, "codex", 7, 12, start},
	} {
		key := mustCreateApiKey(t, client, &service.APIKey{UserID: record.id, Key: fmt.Sprintf("sk-site-summary-%d", index)})
		_, err = repo.Create(ctx, &service.UsageLog{UserID: record.id, APIKeyID: key.ID, AccountID: account.ID, Model: "other", RequestedModel: record.model, TotalCost: 50, ActualCost: record.cost, ImageCount: record.images, CreatedAt: record.at})
		require.NoError(t, err)
	}
	report, err := repo.SiteUsageSummary(ctx, viewer.ID, "auto", start, end)
	require.NoError(t, err)
	require.Equal(t, "vip", report.Group)
	require.Equal(t, []service.SiteUsageRow{
		{Name: fmt.Sprintf("用户 #%d", viewer.ID), Claude: 1, Codex: 2, Other: 3, Total: 6, Requests: 3, Images: 4},
		{Name: "peer", Gemini: 5, Total: 5, Requests: 1, Images: 2},
	}, report.Rows)
	report, err = repo.SiteUsageSummary(ctx, viewer.ID, "all", start, end)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(report.Rows), 3)
	for _, row := range report.Rows {
		require.NotEqual(t, "foreign", row.Name)
	}
	require.Equal(t, float64(4), report.Rows[2].Codex)
	counts, err := repo.SiteImageCounts(ctx, viewer.ID, true, start, end)
	require.NoError(t, err)
	require.Len(t, counts, 1)
	require.Equal(t, int64(4), counts["2026-02-01"].Images)
	require.Equal(t, int64(9), *counts["2026-02-01"].Site)
	counts, err = repo.SiteImageCounts(ctx, viewer.ID, false, start, end)
	require.NoError(t, err)
	require.Nil(t, counts["2026-02-01"].Site)
	require.Equal(t, int64(4), counts["2026-02-01"].Images)
	report, err = repo.SiteUsageSummary(ctx, regular.ID, "auto", end, end.AddDate(0, 0, 1))
	require.NoError(t, err)
	require.Equal(t, "default", report.Group)
	require.Contains(t, report.Rows, service.SiteUsageRow{Name: "regular", Requests: 1, Images: 5})
	report, err = repo.SiteUsageSummary(ctx, viewer.ID, "vip", end, end.AddDate(0, 0, 1))
	require.NoError(t, err)
	require.Contains(t, report.Rows, service.SiteUsageRow{Name: "peer"})
	report, err = repo.SiteUsageSummary(ctx, regular.ID, "all", start, end)
	require.NoError(t, err)
	require.Empty(t, report.Rows)
	counts, err = repo.SiteImageCounts(ctx, regular.ID, true, start, end)
	require.NoError(t, err)
	require.Equal(t, int64(3), counts["2026-02-01"].Images)
	require.Nil(t, counts["2026-02-01"].Site)
}
