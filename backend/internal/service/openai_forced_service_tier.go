package service

import (
	"context"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/tidwall/gjson"
)

// openAIModelSupportsUltrafast reports whether OpenAI offers the Ultrafast
// service tier for the model. It is the single
// source for both the group-forced tier gate and the Ultrafast billing
// multiplier, so a model can never be forced onto Ultrafast yet billed below it.
func openAIModelSupportsUltrafast(model string) bool {
	normalized := normalizeKnownOpenAICodexModel(model)
	// GPT-6.3 Astra has a published price card but no Ultrafast entitlement.
	if normalizeOpenAIGPT63Model(normalized) != "" {
		return false
	}
	return isOpenAIGPT6AstraModel(normalized) || normalized == "gpt-6.1-sol" || normalized == "gpt-6.2-sol" || normalized == "gpt-6.2-astra"
}

const OpenAIForceFastExtraKey = "openai_force_fast"

// Pro accounts own both the upstream tier and its customer surcharge.
// An unset switch is off, including in a group with free or forced Fast.
func proAccountFast(account *Account) (enabled, eligible bool) {
	if !account.IsOpenAIOAuthLike() {
		return false, false
	}
	switch openAISubscriptionPlanKey(account) {
	case "prolite", "pro", "chatgptpro", "promax":
		return account.Extra[OpenAIForceFastExtraKey] == true, true
	}
	return false, false
}

func openAIForcedServiceTier(ctx context.Context, account *Account, model string) string {
	if enabled, eligible := proAccountFast(account); eligible {
		if enabled {
			return OpenAIFastTierPriority
		}
		return ""
	}
	return openAIGroupForcedServiceTier(ctx, account, model)
}

// openAIGroupForcedServiceTier returns the service_tier that the trusted request
// Group forces onto an OpenAI-account request for the given upstream model, or
// "" when the group forces nothing and the client's value is kept.
//
// The two group flags are independent and resolve as Ultrafast > Fast > client:
//   - ForceOpenAIUltrafast applies only to models that support Ultrafast
//     (openAIModelSupportsUltrafast) and yields "ultrafast". When
//     ForceOpenAIUltrafastOAuthOnly is set, only type=oauth accounts qualify.
//   - Otherwise ForceOpenAIFast yields "priority", for every model, subject
//     to its independent ForceOpenAIFastOAuthOnly scope.
//
// So a group with only ForceOpenAIUltrafast leaves unsupported models to the
// client, and a group with both flags falls back to Fast for them.
func openAIGroupForcedServiceTier(ctx context.Context, account *Account, model string) string {
	if ctx == nil || account == nil || account.Platform != PlatformOpenAI {
		return ""
	}
	group, _ := ctx.Value(ctxkey.Group).(*Group)
	if !IsGroupContextValid(group) || !groupSupportsOpenAIFast(group.Platform) {
		return ""
	}
	if group.ForceOpenAIUltrafast &&
		(!group.ForceOpenAIUltrafastOAuthOnly || account.IsOpenAIOAuth()) &&
		openAIModelSupportsUltrafast(model) {
		// Resolve the published Pro entitlement first, then account-specific grants.
		if base := openai.GPT62ModelID(model); base != "" && account.IsOpenAIOAuthLike() {
			if gpt62PlanIncludesUltrafast(account, base) {
				return OpenAIFastTierUltrafast
			}
			metadata, ok := account.GetUpstreamModelMetadata(base)
			if ok && gjson.GetBytes(metadata.CodexToolCapabilities["service_tiers"], `#(id=="ultrafast")`).Exists() {
				return OpenAIFastTierUltrafast
			}
		} else {
			return OpenAIFastTierUltrafast
		}
	}
	if group.ForceOpenAIFast && (!group.ForceOpenAIFastOAuthOnly || account.IsOpenAIOAuth()) {
		return OpenAIFastTierPriority
	}
	return ""
}
