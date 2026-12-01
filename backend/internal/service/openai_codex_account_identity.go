package service

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

const codexAccountIdentityNamespaceVersion = "v1"

const codexAccountIdentitySourceContextKey = "openai_codex_account_identity_source"

// prepareCodexAccountIdentitySource resolves credential shadows once per selected
// attempt. The handler reuses gin.Context across failover attempts, so every entry
// point overwrites the staged source before projecting outbound identity.
func (s *OpenAIGatewayService) prepareCodexAccountIdentitySource(ctx context.Context, c *gin.Context, account *Account) (*Account, error) {
	source := account
	if account != nil && account.IsShadow() {
		resolved, err := resolveCredentialAccount(ctx, s.accountRepo, account)
		if err != nil {
			return nil, err
		}
		source = resolved
	}
	if c != nil {
		c.Set(codexAccountIdentitySourceContextKey, source)
	}
	return source, nil
}

func codexAccountIdentitySource(c *gin.Context, fallback *Account) *Account {
	if c != nil {
		if staged, ok := c.Get(codexAccountIdentitySourceContextKey); ok {
			if source, ok := staged.(*Account); ok && source != nil {
				return source
			}
		}
	}
	return fallback
}

// codexClientSessionID returns the client's own session header, before any
// outbound rewrite.
func codexClientSessionID(c *gin.Context) string {
	if c == nil || c.Request == nil {
		return ""
	}
	return extractClientSessionID(c.Request.Header)
}

// codexAccountIdentityNamespace returns a stable, credential-scoped namespace.
// Multiple local rows that use the same ChatGPT account intentionally share the
// same namespace. Setup tokens use an irreversible bearer fingerprint because
// they have no refresh lifecycle or imported account metadata. Refreshable OAuth
// otherwise falls back only to a persistent fingerprint seed: local row IDs are
// deployment-relative and must never become upstream identity.
func codexAccountIdentityNamespace(account *Account) string {
	if account != nil && account.AuthConnectionID != "" {
		return "connection:" + account.AuthConnectionID
	}
	if account == nil || !account.IsOpenAIOAuthLike() {
		return ""
	}
	if upstreamAccountID := strings.TrimSpace(account.GetChatGPTAccountID()); upstreamAccountID != "" {
		if upstreamUserID := strings.TrimSpace(account.GetCredential("chatgpt_user_id")); upstreamUserID != "" {
			return "chatgpt:" + upstreamAccountID + ":user:" + upstreamUserID
		}
		return "chatgpt:" + upstreamAccountID
	}
	if seed, ok := codexFingerprintSeed(account.Extra); ok {
		return "seed:" + seed
	}
	if account.Type == AccountTypeSetupToken {
		if token := strings.TrimSpace(account.GetOpenAIAccessToken()); token != "" {
			sum := sha256.Sum256([]byte("openai-setup-token:" + token))
			return fmt.Sprintf("setup-token:%x", sum[:16])
		}
	}
	return ""
}

// isolateOpenAIUpstreamSessionID preserves the existing API-key isolation while
// adding the selected OAuth credential namespace. A scheduler failover therefore
// cannot send the same session/conversation identity through two upstream accounts.
func isolateOpenAIUpstreamSessionID(apiKeyID int64, account *Account, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	namespace := codexAccountIdentityNamespace(account)
	if namespace == "" {
		return isolateOpenAISessionID(apiKeyID, raw)
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("u%d:a%s:%s", apiKeyID, namespace, raw)))
	return fmt.Sprintf("%x", sum[:8])
}

func scopeCodexAccountIdentityValue(account *Account, apiKeyID int64, kind, raw string) string {
	raw = strings.TrimSpace(raw)
	namespace := codexAccountIdentityNamespace(account)
	if raw == "" || namespace == "" {
		return raw
	}
	if derived, ok := deriveCodexIdentityCompositeValue(account, apiKeyID, kind, raw); ok {
		return derived
	}
	seed := fmt.Sprintf(
		"sub2api:codex-account-identity:%s:user:%d:account:%s:kind:%s:value:%s",
		codexAccountIdentityNamespaceVersion,
		apiKeyID,
		namespace,
		codexIdentitySeedKind(kind),
		raw,
	)
	if derived, ok := deriveCodexConvergenceIdentityValue(account, seed, raw); ok {
		return derived
	}
	return deriveStableUUIDv4(seed)
}

var (
	codexWindowCompositePattern = regexp.MustCompile(`^([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}):([0-9]+)$`)
	codexParentCompositePattern = regexp.MustCompile(`^([A-Za-z0-9_-]{1,64}):([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})$`)
)

func deriveCodexIdentityCompositeValue(account *Account, apiKeyID int64, kind, raw string) (string, bool) {
	switch kind {
	case "window":
		if match := codexWindowCompositePattern.FindStringSubmatch(raw); match != nil {
			return scopeCodexAccountIdentityValue(account, apiKeyID, "thread", match[1]) + ":" + match[2], true
		}
	case "prompt-cache":
		if match := codexParentCompositePattern.FindStringSubmatch(raw); match != nil {
			return match[1] + ":" + scopeCodexAccountIdentityValue(account, apiKeyID, "thread", match[2]), true
		}
	}
	return "", false
}

var codexAccountIdentityFields = []struct {
	name string
	kind string
}{
	{name: "installation_id", kind: "installation"},
	{name: "x-codex-installation-id", kind: "installation"},
	{name: "session_id", kind: "session"},
	{name: "session-id", kind: "session"},
	{name: "thread_id", kind: "thread"},
	{name: "thread-id", kind: "thread"},
	{name: "turn_id", kind: "turn"},
	{name: "turn-id", kind: "turn"},
	{name: "window_id", kind: "window"},
	{name: "x-codex-window-id", kind: "window"},
	{name: "x-client-request-id", kind: "request"},
}

func applyCodexAccountIdentityFields(values map[string]any, account *Account, apiKeyID int64) bool {
	if values == nil || codexAccountIdentityNamespace(account) == "" {
		return false
	}
	changed := false
	for _, field := range codexAccountIdentityFields {
		raw, ok := values[field.name].(string)
		if !ok || strings.TrimSpace(raw) == "" {
			continue
		}
		next := scopeCodexAccountIdentityValue(account, apiKeyID, field.kind, raw)
		if next != raw {
			values[field.name] = next
			changed = true
		}
	}
	if applyCodexConvergenceIdentityFields(values, account, apiKeyID) {
		changed = true
	}
	return changed
}

func applyCodexAccountIdentityEmbeddedMetadata(values map[string]any, account *Account, apiKeyID int64) bool {
	raw, ok := values[openAIWSTurnMetadataHeader].(string)
	if !ok || strings.TrimSpace(raw) == "" {
		return false
	}
	next := scopeCodexAccountTurnMetadata(raw, account, apiKeyID)
	if next == raw {
		return false
	}
	values[openAIWSTurnMetadataHeader] = next
	return true
}

func scopeCodexAccountTurnMetadata(raw string, account *Account, apiKeyID int64) string {
	if !gjson.Valid(raw) || !gjson.Parse(raw).IsObject() {
		return raw
	}
	return escapeCodexTurnMetadataNonASCII(rewriteCodexJSONMembers(raw, func(name string, value gjson.Result) (string, bool) {
		if value.Type != gjson.String {
			return "", false
		}
		field := map[string]any{name: value.Str}
		if !applyCodexAccountIdentityFields(field, account, apiKeyID) {
			return "", false
		}
		next, err := marshalCodexTurnMetadataValue(field[name])
		return next, err == nil
	}))
}

// codexPromptCacheKeyKind scopes a prompt_cache_key that names the client's
// session in the session namespace, so it stays equal to the scoped session.
// Codex derives the key from its session-id header, which matches
// client_metadata.session_id except on an ephemeral fork such as thread/sample:
// the fork names itself in the metadata but keeps its parent's header and key.
func codexPromptCacheKeyKind(promptCacheKey, bodySessionID, clientSessionID string) string {
	for _, sessionID := range []string{bodySessionID, clientSessionID} {
		if strings.TrimSpace(sessionID) != "" && promptCacheKey == sessionID {
			return "session"
		}
	}
	return "prompt-cache"
}

func firstCodexClientSessionID(clientSessionIDs []string) string {
	if len(clientSessionIDs) > 0 {
		return clientSessionIDs[0]
	}
	return ""
}

// Apply both accepted Responses metadata locations from their original values.
// Do not flatten the response envelope or replace unrelated nested fields.
func applyCodexAccountIdentityClientMetadataMap(requestBody map[string]any, account *Account, apiKeyID int64, clientSessionIDs ...string) bool {
	if requestBody == nil || codexAccountIdentityNamespace(account) == "" {
		return false
	}
	clientSessionID := firstCodexClientSessionID(clientSessionIDs)
	changed := applyCodexAccountIdentitySectionMap(requestBody, account, apiKeyID, clientSessionID)
	if response, ok := requestBody["response"].(map[string]any); ok {
		if applyCodexAccountIdentitySectionMap(response, account, apiKeyID, clientSessionID) {
			changed = true
		}
	}
	return changed
}

func applyCodexAccountIdentitySectionMap(requestBody map[string]any, account *Account, apiKeyID int64, clientSessionID string) bool {
	if requestBody == nil || codexAccountIdentityNamespace(account) == "" {
		return false
	}
	changed := false
	clientMetadata, _ := requestBody["client_metadata"].(map[string]any)
	originalBodySessionID := ""
	if clientMetadata != nil {
		originalBodySessionID, _ = clientMetadata["session_id"].(string)
		if applyCodexAccountIdentityFields(clientMetadata, account, apiKeyID) {
			changed = true
		}
		if applyCodexAccountIdentityEmbeddedMetadata(clientMetadata, account, apiKeyID) {
			changed = true
		}
	}
	if raw, ok := requestBody["prompt_cache_key"].(string); ok && strings.TrimSpace(raw) != "" {
		kind := codexPromptCacheKeyKind(raw, originalBodySessionID, clientSessionID)
		next := scopeCodexAccountIdentityValue(account, apiKeyID, kind, raw)
		if next != raw {
			requestBody["prompt_cache_key"] = next
			changed = true
		}
	}
	return changed
}

// applyCodexAccountIdentityClientMetadataRaw scopes only the small identity
// subobjects member-by-member. The passthrough hot path never unmarshals the
// large request body.
func applyCodexAccountIdentityClientMetadataRaw(body []byte, account *Account, apiKeyID int64, clientSessionIDs ...string) ([]byte, bool, error) {
	if len(body) == 0 || codexAccountIdentityNamespace(account) == "" {
		return body, false, nil
	}
	root := gjson.ParseBytes(body)
	if !root.IsObject() || !gjson.ValidBytes(body) {
		return body, false, nil
	}

	clientSessionID := firstCodexClientSessionID(clientSessionIDs)
	var rewriteSection func(string) string
	rewriteSection = func(raw string) string {
		if !gjson.Valid(raw) || !gjson.Parse(raw).IsObject() {
			return raw
		}
		originalSessionID := gjson.Get(raw, "client_metadata.session_id").String()
		return rewriteCodexJSONMembers(raw, func(name string, value gjson.Result) (string, bool) {
			if name == "response" && value.IsObject() {
				rewritten := rewriteSection(value.Raw)
				return rewritten, rewritten != value.Raw
			}
			if name == "client_metadata" && value.IsObject() {
				rewritten := rewriteCodexJSONMembers(value.Raw, func(key string, member gjson.Result) (string, bool) {
					if key == openAIWSTurnMetadataHeader && member.Type == gjson.String {
						metadata := scopeCodexAccountTurnMetadata(member.Str, account, apiKeyID)
						encoded, err := marshalCodexTurnMetadataValue(metadata)
						return encoded, err == nil && metadata != member.Str
					}
					if member.Type != gjson.String {
						return "", false
					}
					field := map[string]any{key: member.Str}
					if !applyCodexAccountIdentityFields(field, account, apiKeyID) {
						return "", false
					}
					encoded, err := marshalCodexTurnMetadataValue(field[key])
					return encoded, err == nil
				})
				return rewritten, rewritten != value.Raw
			}
			if name != "prompt_cache_key" || value.Type != gjson.String || strings.TrimSpace(value.Str) == "" {
				return "", false
			}
			kind := codexPromptCacheKeyKind(value.Str, originalSessionID, clientSessionID)
			scoped := scopeCodexAccountIdentityValue(account, apiKeyID, kind, value.Str)
			if scoped == value.Str {
				return "", false
			}
			encoded, err := marshalCodexTurnMetadataValue(scoped)
			return encoded, err == nil
		})
	}
	raw := string(body)
	next := rewriteSection(raw)
	return []byte(next), next != raw, nil
}

func applyCodexAccountIdentityHeaders(headers http.Header, account *Account, apiKeyID int64) {
	if headers == nil || codexAccountIdentityNamespace(account) == "" {
		return
	}
	for _, field := range codexAccountIdentityFields {
		// Underscore session/conversation headers are rebuilt separately from the
		// prompt cache key by each request builder.
		if field.name == "session_id" {
			continue
		}
		raw := strings.TrimSpace(headers.Get(field.name))
		if raw != "" {
			headers.Set(field.name, scopeCodexAccountIdentityValue(account, apiKeyID, field.kind, raw))
		}
	}
	if raw := headers.Get(openAIWSTurnMetadataHeader); strings.TrimSpace(raw) != "" {
		headers.Set(openAIWSTurnMetadataHeader, scopeCodexAccountTurnMetadata(raw, account, apiKeyID))
	}
}
