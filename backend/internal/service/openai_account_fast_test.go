package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestOpenAIAccountFast(t *testing.T) {
	ctx := context.Background()
	svc := &OpenAIGatewayService{}
	a := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth, Extra: map[string]any{OpenAIForceFastExtraKey: true}}
	for _, plan := range []string{"pro_lite", "pro", "chatgpt_pro", "Pro-Max"} {
		a.Credentials = map[string]any{"plan_type": plan}
		body, err := svc.applyOpenAIFastPolicyToBody(ctx, a, "gpt-5.5", []byte(`{"service_tier":"default"}`))
		require.NoError(t, err)
		require.Equal(t, "priority", gjson.GetBytes(body, "service_tier").String(), plan)
		frame, blocked, err := svc.applyOpenAIFastPolicyToWSResponseCreate(ctx, a, "gpt-5.5", []byte(`{"type":"response.create"}`))
		require.NoError(t, err)
		require.Nil(t, blocked)
		require.Equal(t, "priority", gjson.GetBytes(frame, "service_tier").String(), plan)
	}
	group := &Group{ID: 1, Hydrated: true, Status: StatusActive, Platform: PlatformOpenAI, ForceOpenAIUltrafast: true}
	groupCtx := context.WithValue(ctx, ctxkey.Group, group)
	require.Equal(t, "priority", openAIForcedServiceTier(groupCtx, a, "gpt-6.2-sol"))
	for _, plan := range []string{"plus", "self_serve_business_prolite", "edu_pro", ""} {
		a.Credentials["plan_type"] = plan
		require.Empty(t, openAIForcedServiceTier(ctx, a, "gpt-5.5"))
	}
	a.Credentials["plan_type"] = "pro"
	a.Type = AccountTypeAPIKey
	require.Empty(t, openAIForcedServiceTier(ctx, a, "gpt-5.5"))
	a.Type = AccountTypeSetupToken
	require.Equal(t, "priority", openAIForcedServiceTier(ctx, a, "gpt-5.5"))
	a.Extra[OpenAIForceFastExtraKey] = false
	require.Empty(t, openAIForcedServiceTier(ctx, a, "gpt-5.5"))
	group.ForceOpenAIFast = true
	require.Empty(t, openAIForcedServiceTier(groupCtx, a, "gpt-5.5"))
	a.Credentials["plan_type"] = "plus"
	require.Equal(t, "priority", openAIForcedServiceTier(groupCtx, a, "gpt-5.5"))
}

func TestOpenAIAccountFastSettlement(t *testing.T) {
	quote := func(enabled bool, clientTier string, groupFast bool) *UsageLog {
		repo := &openAIRecordUsageLogRepoStub{inserted: true}
		svc := newOpenAIRecordUsageServiceForTest(repo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
		gid := int64(77)
		group := &Group{ID: gid, Hydrated: true, Status: StatusActive, Platform: PlatformOpenAI, RateMultiplier: .6, ForceOpenAIFast: groupFast, FreeOpenAIFast: groupFast}
		ctx := context.WithValue(context.Background(), ctxkey.Group, group)
		a := &Account{ID: 3, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Credentials: map[string]any{"plan_type": "prolite"}, Extra: map[string]any{OpenAIForceFastExtraKey: enabled}}
		body, err := svc.applyOpenAIFastPolicyToBody(ctx, a, "gpt-5.4", []byte(`{"service_tier":"`+clientTier+`"}`))
		require.NoError(t, err)
		tier := gjson.GetBytes(body, "service_tier").String()
		err = svc.RecordUsage(ctx, &OpenAIRecordUsageInput{
			Result: &OpenAIForwardResult{RequestID: "fixture", Model: "gpt-5.4", ServiceTier: &tier, Duration: time.Second, Usage: OpenAIUsage{InputTokens: 10000, OutputTokens: 1000}},
			APIKey: &APIKey{ID: 1, GroupID: &gid, Group: group}, User: &User{ID: 2}, Account: a,
		})
		require.NoError(t, err)
		require.NotNil(t, repo.lastLog)
		return repo.lastLog
	}
	standard := quote(false, "default", true)
	paid := quote(false, "priority", true)
	require.Positive(t, standard.ActualCost)
	require.Greater(t, paid.ActualCost, standard.ActualCost)
	require.Equal(t, quote(false, "priority", false).ActualCost, paid.ActualCost)
	for _, clientTier := range []string{"", "default", "priority", "ultrafast"} {
		forced := quote(true, clientTier, false)
		require.Equal(t, "priority", *forced.ServiceTier)
		require.Equal(t, standard.ActualCost, forced.ActualCost)
		require.Equal(t, paid.TotalCost, forced.TotalCost)
		require.True(t, forced.CustomerCostDetails.FreeFast)
	}
	t.Logf("standard=%g client_fast=%g", standard.ActualCost, paid.ActualCost)
}
