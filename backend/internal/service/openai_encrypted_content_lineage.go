package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

// invalid_encrypted_content 失效密文 lineage。
//
// 上游判定某轮请求中的加密 reasoning/compaction 项不可解后，同一失效密文会随
// 客户端维护的会话历史在后续每一轮重新出现，重复触发"整包被拒→剥离→重试/
// 重连"。这里在 OpenAIWSStateStore 中记录已被上游拒绝过的 encrypted_content 摘要
// （带 TTL 与容量自保护）：精准定位到条目的记录按账号共享给同 API Key 的其他线程，
// 未定位到条目的记录按账号+会话隔离在当前线程内；后续请求进场时仅剥离摘要命中
// 的项，新生成的密文摘要不同，不会被误删。

const openAIWSFallbackReasonInvalidEncryptedContent = "invalid_encrypted_content"

// openAIWSIngressSessionHashContextKey 在 gin context 中携带 ingress 会话哈希，
// 供 HTTP bridge turn 内的 lineage 记录复用同一会话键。
const openAIWSIngressSessionHashContextKey = "openai_ws_ingress_session_hash"

// openAIStreamInvalidEncryptedContentContextKey 标记本次上游流内出现过
// invalid_encrypted_content 拒绝（error / response.failed 事件）。流内拒绝发生时
// 尚未提交输出且输入可安全恢复时，由 Forward 在同账号重试一次；其他情况
// 读取该标记补记 lineage，让下一轮进场预剥离可明确归属的同一失效密文。
const openAIStreamInvalidEncryptedContentContextKey = "openai_stream_invalid_encrypted_content"

// isOpenAIInvalidEncryptedContentEvent 判断流内 error / response.failed 事件是否
// 为上游 invalid_encrypted_content 拒绝。判定规则复用 isExcelBPSInvalidEncryptedContent
// （显式错误码优先，缺码时才匹配固定诊断文案），并覆盖 response.failed 嵌套的
// response.error。
func isOpenAIInvalidEncryptedContentEvent(payload []byte) bool {
	if isExcelBPSInvalidEncryptedContent(payload) {
		return true
	}
	nested := gjson.GetBytes(payload, "response.error")
	if !nested.IsObject() {
		return false
	}
	return isExcelBPSInvalidEncryptedContent([]byte(`{"error":` + nested.Raw + `}`))
}

func markOpenAIStreamInvalidEncryptedContent(c *gin.Context, rejection []byte) {
	if c != nil {
		if len(rejection) > 65536 {
			rejection = nil
		}
		c.Set(openAIStreamInvalidEncryptedContentContextKey, true)
		c.Set(openAIStreamEncryptedRejectionContextKey, append([]byte(nil), rejection...))
	}
}

// takeOpenAIStreamInvalidEncryptedContent 读取并清除流内拒绝标记，避免同一请求
// 内后续尝试误用上一次尝试遗留的标记。
func takeOpenAIStreamInvalidEncryptedContent(c *gin.Context) bool {
	if c == nil {
		return false
	}
	value, ok := c.Get(openAIStreamInvalidEncryptedContentContextKey)
	if !ok {
		return false
	}
	c.Set(openAIStreamInvalidEncryptedContentContextKey, false)
	flagged, _ := value.(bool)
	return flagged
}

// openAIInvalidEncryptedItemIDPattern 匹配上游 invalid_encrypted_content 报错中点名的
// 具体条目 ID，例如：
//
//	"The encrypted content for item cmp_123 could not be verified."
//	"The encrypted content for item 'rs_456' could not be verified."
var openAIInvalidEncryptedItemIDPattern = regexp.MustCompile(`(?i)\bfor\s+item(?:(?:_id|\s+id)\b)?(?:\s*[:=]\s*|\s+)["']?([a-zA-Z0-9][a-zA-Z0-9_-]*)["']?`)

func extractOpenAIInvalidEncryptedItemIDs(errMessage string) []string {
	matches := openAIInvalidEncryptedItemIDPattern.FindAllStringSubmatch(errMessage, -1)
	if len(matches) == 0 {
		return nil
	}
	ids := make([]string, 0, len(matches))
	seen := make(map[string]struct{}, len(matches))
	for _, match := range matches {
		id := match[1]
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids
}

func openAIWSSessionInvalidEncryptedLineageKey(sessionHash string, apiKeyID, accountID int64) string {
	sessionHash = strings.TrimSpace(sessionHash)
	if sessionHash == "" {
		return ""
	}
	return fmt.Sprintf("encrypted:v2:%d:%d:%s", apiKeyID, accountID, sessionHash)
}

func openAIWSAccountInvalidEncryptedLineageKey(apiKeyID, accountID int64) string {
	if apiKeyID <= 0 || accountID <= 0 {
		return ""
	}
	return fmt.Sprintf("acct:%d:%d", apiKeyID, accountID)
}

func parseOpenAIWSResponseFailedErrorFields(raw []byte) (code, errType, message string) {
	if len(raw) == 0 {
		return "", "", ""
	}
	errObj := gjson.Get(openAIWSPayloadStringView(raw), "response.error")
	if !errObj.Exists() || !errObj.IsObject() {
		return "", "", ""
	}
	return strings.TrimSpace(errObj.Get("code").String()),
		strings.TrimSpace(errObj.Get("type").String()),
		strings.TrimSpace(errObj.Get("message").String())
}

func openAIEncryptedContentDigest(encrypted string) string {
	sum := sha256.Sum256([]byte(encrypted))
	return hex.EncodeToString(sum[:])
}

// openAIEncryptedRecoveryAmbiguous refuses to guess which of several ciphertexts
// failed, or to delete a compaction that may be the only conversation history.
// Null-only reasoning cleanup is still allowed for legacy provider compatibility.
func openAIEncryptedRecoveryAmbiguous(input any) bool {
	count := 0
	unsafe := false
	visit := func(value any) {
		item, ok := value.(map[string]any)
		if !ok {
			return
		}
		encrypted, _ := item["encrypted_content"].(string)
		if encrypted == "" {
			return
		}
		count++
		kind, _ := item["type"].(string)
		if strings.TrimSpace(kind) != "reasoning" {
			unsafe = true
		}
	}
	switch items := input.(type) {
	case []any:
		for _, item := range items {
			visit(item)
		}
	case []map[string]any:
		for _, item := range items {
			visit(item)
		}
	case map[string]any:
		visit(items)
	}
	return unsafe || count > 1
}

// Keep provider-specific sanitization (for example Grok compaction recovery)
// independent of native OpenAI's opaque-history safety policy.
func trimOpenAIEncryptedReasoningItemsForRecovery(body map[string]any) bool {
	if openAIEncryptedRecoveryAmbiguous(body["input"]) {
		return false
	}
	return trimOpenAIEncryptedReasoningItems(body)
}

func sanitizeOpenAIRecoveryInputItem(item any, invalid map[string]struct{}, stripReasoningID bool) (any, bool, bool) {
	if value, ok := item.(map[string]any); ok {
		kind, _ := value["type"].(string)
		switch strings.TrimSpace(kind) {
		case "compaction":
			id, _ := value["id"].(string)
			cipher, _ := value["encrypted_content"].(string)
			if _, named := invalid[openAIRejectedCompactionKey(id, openAIEncryptedContentDigest(cipher))]; named {
				return nil, true, false
			}
			return item, false, true
		case "compaction_summary":
			return item, false, true
		case "reasoning":
			// A cached WS turn may predate a settings change. Never leave
			// its stateless ID behind when dropping the matching ciphertext.
			id, _ := value["id"].(string)
			if stripReasoningID && strings.HasPrefix(id, "rs_") {
				delete(value, "id")
			}
		}
	}
	return sanitizeEncryptedReasoningInputItem(item)
}

func openAIEncryptedLineageItemType(itemType string) bool {
	switch strings.TrimSpace(itemType) {
	case "reasoning", "compaction", "compaction_summary":
		return true
	default:
		return false
	}
}

// collectOpenAIEncryptedContentDigestsForErrorRaw 收集本次报错应记入 lineage 的密文摘要。
// 优先匹配报错中点名的条目 ID，避免误伤同请求里其他有效历史；未点名时，
// 仅在无 previous_response_id（排除服务端历史干扰）且整包只有单个密文摘要时视为精准命中。
func collectOpenAIEncryptedContentDigestsForErrorRaw(payload []byte, errMessage string) ([]string, bool) {
	if len(payload) == 0 {
		return nil, false
	}
	raw := openAIWSPayloadStringView(payload)
	input := gjson.Get(raw, "input")
	if !input.Exists() {
		return nil, false
	}
	candidateIDs := extractOpenAIInvalidEncryptedItemIDs(errMessage)
	if len(candidateIDs) > 1 || !openAIEncryptedJSONUnambiguous(payload) {
		return nil, false
	}
	var targetID string
	if len(candidateIDs) == 1 {
		targetID = candidateIDs[0]
	}

	var allDigests []string
	var matchedDigest string
	matches := 0
	counts := make(map[string]int)
	appendItem := func(item gjson.Result) {
		matched := targetID != "" && item.Get("id").String() == targetID
		if matched {
			matches++
		}
		encrypted := item.Get("encrypted_content")
		if encrypted.Type != gjson.String || encrypted.String() == "" {
			return
		}
		digest := openAIEncryptedContentDigest(encrypted.String())
		counts[digest]++
		kind := item.Get("type").String()
		if !openAIEncryptedLineageItemType(kind) {
			return
		}
		if counts[digest] == 1 {
			allDigests = append(allDigests, digest)
		}
		if matched && ((kind == "compaction" && strings.HasPrefix(targetID, "cmp_")) || (kind == "reasoning" && strings.HasPrefix(targetID, "rs_"))) {
			matchedDigest = digest
		}
	}
	if input.IsArray() {
		input.ForEach(func(_, item gjson.Result) bool {
			appendItem(item)
			return true
		})
	} else if input.IsObject() {
		appendItem(input)
	}
	if matches > 1 {
		return nil, false
	}
	if matchedDigest != "" {
		if counts[matchedDigest] != 1 {
			return nil, false
		}
		return []string{matchedDigest}, true
	}
	if len(allDigests) == 0 {
		return nil, false
	}
	hasPreviousResponseID := strings.TrimSpace(gjson.Get(raw, "previous_response_id").String()) != ""
	unambiguousSingle := len(allDigests) == 1 && counts[allDigests[0]] == 1 && targetID == "" && !hasPreviousResponseID
	return allDigests, unambiguousSingle
}

// collectOpenAIEncryptedContentDigestsRaw only attributes a generic rejection
// when there is one reasoning ciphertext. Multiple or opaque-history items are
// not evidence that every input ciphertext is invalid. No plaintext is retained.
func collectOpenAIEncryptedContentDigestsRaw(payload []byte) []string {
	input := gjson.Get(openAIWSPayloadStringView(payload), "input")
	count := 0
	var digest string
	unsafe := false
	visit := func(item gjson.Result) {
		encrypted := item.Get("encrypted_content")
		if encrypted.Type != gjson.String || encrypted.String() == "" {
			return
		}
		count++
		if strings.TrimSpace(item.Get("type").String()) != "reasoning" {
			unsafe = true
			return
		}
		digest = openAIEncryptedContentDigest(encrypted.String())
	}
	if input.IsArray() {
		input.ForEach(func(_, item gjson.Result) bool { visit(item); return true })
	} else if input.IsObject() {
		visit(input)
	}
	if unsafe || count != 1 {
		return nil
	}
	return []string{digest}
}

// stripOpenAIInvalidEncryptedContentItems 剥离 input 中摘要命中 invalid 的密文
// 项。无状态回放连带删除已失效的推理 ID，其他请求仅剥
// encrypted_content（连带 content:null 清理与空骨架删除）；压缩历史仅在上游明确点名且密文一致时剥离。
// 返回被改写的项数。
func stripOpenAIInvalidEncryptedContentItems(reqBody map[string]any, invalid map[string]struct{}, stripIDs ...bool) int {
	stripReasoningID := len(stripIDs) > 0 && stripIDs[0]
	if len(reqBody) == 0 || len(invalid) == 0 {
		return 0
	}
	inputValue, has := reqBody["input"]
	if !has {
		return 0
	}
	counts := openAIEncryptedInputCounts(inputValue)
	stripped := 0
	stripItem := func(item any) (next any, changed bool, keep bool) {
		inputItem, ok := item.(map[string]any)
		if !ok {
			return item, false, true
		}
		encrypted, ok := inputItem["encrypted_content"].(string)
		if !ok || encrypted == "" {
			return item, false, true
		}
		if counts[encrypted] != 1 {
			return item, false, true
		}
		if _, hit := invalid[openAIEncryptedContentDigest(encrypted)]; !hit {
			return item, false, true
		}
		return sanitizeOpenAIRecoveryInputItem(item, invalid, stripReasoningID)
	}
	switch input := inputValue.(type) {
	case []any:
		filtered := input[:0]
		for _, item := range input {
			nextItem, changed, keep := stripItem(item)
			if changed {
				stripped++
			}
			if !keep {
				continue
			}
			filtered = append(filtered, nextItem)
		}
		if stripped == 0 {
			return 0
		}
		if len(filtered) == 0 {
			delete(reqBody, "input")
			return stripped
		}
		reqBody["input"] = filtered
		return stripped
	case []map[string]any:
		filtered := input[:0]
		for _, item := range input {
			nextItem, changed, keep := stripItem(item)
			if changed {
				stripped++
			}
			if !keep {
				continue
			}
			nextMap, ok := nextItem.(map[string]any)
			if !ok {
				filtered = append(filtered, item)
				continue
			}
			filtered = append(filtered, nextMap)
		}
		if stripped == 0 {
			return 0
		}
		if len(filtered) == 0 {
			delete(reqBody, "input")
			return stripped
		}
		reqBody["input"] = filtered
		return stripped
	case map[string]any:
		nextItem, changed, keep := stripItem(input)
		if !changed {
			return 0
		}
		if !keep {
			delete(reqBody, "input")
			return 1
		}
		nextMap, ok := nextItem.(map[string]any)
		if !ok {
			return 0
		}
		reqBody["input"] = nextMap
		return 1
	default:
		return 0
	}
}

// openAIRawPayloadHasInvalidEncryptedContent 探测 raw payload 是否携带命中
// invalid 摘要的密文项；零命中的常态路径不做任何改写。payload 须遵守 replay
// 所有权不变式（零拷贝视图解析）。
func openAIRawPayloadHasInvalidEncryptedContent(payload []byte, invalid map[string]struct{}) bool {
	if len(payload) == 0 || len(invalid) == 0 {
		return false
	}
	input := gjson.Get(openAIWSPayloadStringView(payload), "input")
	if !input.Exists() {
		return false
	}
	hit := false
	checkItem := func(item gjson.Result) bool {
		encrypted := item.Get("encrypted_content")
		if encrypted.Type != gjson.String || encrypted.String() == "" {
			return false
		}
		_, matched := invalid[openAIEncryptedContentDigest(encrypted.String())]
		return matched
	}
	if input.IsArray() {
		input.ForEach(func(_, item gjson.Result) bool {
			if checkItem(item) {
				hit = true
				return false
			}
			return true
		})
		return hit
	}
	if input.IsObject() {
		return checkItem(input)
	}
	return false
}

// stripOpenAIInvalidEncryptedContentFromReplayItems 对 replay 历史序列做同款
// 剥离。有改动时返回新头数组，命中项以重写后的新正文整体替换（遵守 replay
// 所有权不变式，原正文不被修改）；未命中时原样返回。
func stripOpenAIInvalidEncryptedContentFromReplayItems(items []json.RawMessage, invalid map[string]struct{}, stripReasoningID bool) ([]json.RawMessage, int) {
	if len(items) == 0 || len(invalid) == 0 {
		return items, 0
	}
	hit := false
	for _, item := range items {
		encrypted := gjson.Get(openAIWSPayloadStringView(item), "encrypted_content")
		if encrypted.Type != gjson.String || encrypted.String() == "" {
			continue
		}
		if _, matched := invalid[openAIEncryptedContentDigest(encrypted.String())]; matched {
			hit = true
			break
		}
	}
	if !hit {
		return items, 0
	}
	counts := map[string]int{}
	for _, item := range items {
		counts[gjson.GetBytes(item, "encrypted_content").String()]++
	}
	stripped := 0
	next := make([]json.RawMessage, 0, len(items))
	for _, item := range items {
		var decoded map[string]any
		if err := decodeOpenAIJSONUseNumber(item, &decoded); err != nil {
			next = append(next, item)
			continue
		}
		encrypted, ok := decoded["encrypted_content"].(string)
		if !ok || encrypted == "" {
			next = append(next, item)
			continue
		}
		if counts[encrypted] != 1 {
			next = append(next, item)
			continue
		}
		if _, matched := invalid[openAIEncryptedContentDigest(encrypted)]; !matched {
			next = append(next, item)
			continue
		}
		nextItem, changed, keep := sanitizeOpenAIRecoveryInputItem(decoded, invalid, stripReasoningID)
		if !changed {
			next = append(next, item)
			continue
		}
		stripped++
		if !keep {
			continue
		}
		rebuilt, err := marshalOpenAIUpstreamJSON(nextItem)
		if err != nil {
			next = append(next, item)
			stripped--
			continue
		}
		next = append(next, json.RawMessage(rebuilt))
	}
	if stripped == 0 {
		return items, 0
	}
	return next, stripped
}

// stripOpenAIInvalidEncryptedContentRaw 是 raw JSON 版剥离：先零成本探测，命中
// 才解码改写重编码。返回改写后的 payload 与剥离项数；未命中时原样返回。
func stripOpenAIInvalidEncryptedContentRaw(payload []byte, invalid map[string]struct{}, stripReasoningID bool) ([]byte, int, error) {
	if !openAIRawPayloadHasInvalidEncryptedContent(payload, invalid) || !openAIEncryptedJSONUnambiguous(payload) {
		return payload, 0, nil
	}
	var decoded map[string]any
	if err := decodeOpenAIJSONUseNumber(payload, &decoded); err != nil {
		return payload, 0, err
	}
	stripped := stripOpenAIInvalidEncryptedContentItems(decoded, invalid, stripReasoningID)
	if stripped == 0 {
		return payload, 0, nil
	}
	rebuilt, err := marshalOpenAIUpstreamJSON(decoded)
	if err != nil {
		return payload, 0, err
	}
	return rebuilt, stripped, nil
}

func (s *OpenAIGatewayService) markOpenAIWSInvalidEncryptedContentLineage(groupID int64, sessionHash string, digests []string) {
	if s == nil || len(digests) == 0 || strings.TrimSpace(sessionHash) == "" {
		return
	}
	stateStore := s.getOpenAIWSStateStore()
	if stateStore == nil {
		return
	}
	stateStore.MarkSessionInvalidEncryptedContent(groupID, sessionHash, digests, s.openAIWSSessionStickyTTL())
}

// sessionInvalidEncryptedContentDigests 返回会话已知失效密文摘要；全局无记录
// 时（常态）零成本返回 nil。
func (s *OpenAIGatewayService) sessionInvalidEncryptedContentDigests(groupID int64, sessionHash string) map[string]struct{} {
	if s == nil || strings.TrimSpace(sessionHash) == "" {
		return nil
	}
	stateStore := s.getOpenAIWSStateStore()
	if stateStore == nil || !stateStore.HasAnySessionInvalidEncryptedContent() {
		return nil
	}
	return stateStore.GetSessionInvalidEncryptedContentDigests(groupID, sessionHash)
}

// markOpenAIWSInvalidEncryptedContentLineageForAccount 记录被上游拒绝的密文摘要。
// shareAcrossThreads 为 true 且具备 API Key 与账号标识时写入账号级 lineage，
// 让同账号下的自动审核、子智能体与主线程共享该记录；否则按账号+会话作用域写入，
// 避免未定位错误跨线程外溢，也避免路由回原账号时误剥离。
func (s *OpenAIGatewayService) markOpenAIWSInvalidEncryptedContentLineageForAccount(
	groupID int64,
	sessionHash string,
	apiKeyID int64,
	accountID int64,
	digests []string,
	shareAcrossThreads bool,
) {
	if s == nil || len(digests) == 0 {
		return
	}
	stateStore := s.getOpenAIWSStateStore()
	if stateStore == nil {
		return
	}
	// Without an account key the session namespace is reserved for proven
	// rejections. Never mix ambiguous observations into that fallback.
	if !shareAcrossThreads && (apiKeyID <= 0 || accountID <= 0) {
		return
	}
	ttl := s.openAIWSSessionStickyTTL()
	if shareAcrossThreads {
		if acctKey := openAIWSAccountInvalidEncryptedLineageKey(apiKeyID, accountID); acctKey != "" {
			stateStore.MarkSessionInvalidEncryptedContent(groupID, acctKey, digests, ttl)
			return
		}
	}
	if sessKey := openAIWSSessionInvalidEncryptedLineageKey(sessionHash, apiKeyID, accountID); sessKey != "" {
		stateStore.MarkSessionInvalidEncryptedContent(groupID, sessKey, digests, ttl)
	}
}

// Only targeted entries may rewrite history. When no account key can be
// formed, confirmed rejections are instead isolated to this session.
func (s *OpenAIGatewayService) confirmedEncryptedContentDigests(groupID int64, sessionHash string, apiKeyID, accountID int64) map[string]struct{} {
	if apiKeyID > 0 && accountID > 0 {
		sessionHash = ""
	}
	return s.invalidEncryptedContentDigestsForAccount(groupID, sessionHash, apiKeyID, accountID)
}

// invalidEncryptedContentDigestsForAccount 返回当前账号下本会话及同 API Key 已知失效的
// 密文摘要并集；全局无记录时（常态）零成本返回 nil。
func (s *OpenAIGatewayService) invalidEncryptedContentDigestsForAccount(
	groupID int64,
	sessionHash string,
	apiKeyID int64,
	accountID int64,
) map[string]struct{} {
	if s == nil {
		return nil
	}
	stateStore := s.getOpenAIWSStateStore()
	if stateStore == nil || !stateStore.HasAnySessionInvalidEncryptedContent() {
		return nil
	}
	var sessionDigests map[string]struct{}
	if sessKey := openAIWSSessionInvalidEncryptedLineageKey(sessionHash, apiKeyID, accountID); sessKey != "" {
		sessionDigests = stateStore.GetSessionInvalidEncryptedContentDigests(groupID, sessKey)
	}
	var accountDigests map[string]struct{}
	if acctKey := openAIWSAccountInvalidEncryptedLineageKey(apiKeyID, accountID); acctKey != "" {
		accountDigests = stateStore.GetSessionInvalidEncryptedContentDigests(groupID, acctKey)
	}
	if len(sessionDigests) == 0 {
		return accountDigests
	}
	if len(accountDigests) == 0 {
		return sessionDigests
	}
	for digest := range accountDigests {
		sessionDigests[digest] = struct{}{}
	}
	return sessionDigests
}

// openAIWSLineageSessionHashFromContext 取 lineage 会话键：优先 ingress 循环
// 写入的会话哈希（与读取侧同键），否则按请求体派生。
func (s *OpenAIGatewayService) openAIWSLineageSessionHashFromContext(c *gin.Context, body []byte) string {
	if c != nil {
		if fromCtx := strings.TrimSpace(c.GetString(openAIWSIngressSessionHashContextKey)); fromCtx != "" {
			return fromCtx
		}
	}
	return s.GenerateSessionHash(c, body)
}

// openAIWSInvalidEncryptedTurnTracker 跟踪单轮响应流里的 invalid_encrypted_content 报错。
// 等待终态再提交，成功则清空；点名拒绝优先于同轮的泛化错误。
type openAIWSInvalidEncryptedTurnTracker struct {
	svc            *OpenAIGatewayService
	groupID        int64
	sessionHash    string
	apiKeyID       int64
	accountID      int64
	turn           int
	logKey         string
	payload        []byte
	pending        []string
	markedTargeted bool
}

// Generic multi-item failures are observations, not proof against any one
// item. Keep those candidates thread-local and out of automatic stripping.
func openAIEncryptedLineageEvidence(payload, rejection []byte) ([]string, bool) {
	if digests := openAIRejectedEncryptedDigests(payload, rejection); len(digests) > 0 {
		return digests, true
	}
	code, message := openAIEncryptedRejectionFields(rejection)
	if code == "" && len(rejection) <= 65536 && openAIEncryptedJSONUnambiguous(rejection) {
		root := gjson.ParseBytes(rejection)
		e := root.Get("error")
		if !root.Get("response").Exists() && !root.Get("code").Exists() && !root.Get("message").Exists() &&
			e.Get("type").String() == "invalid_request_error" && e.Get("code").Type == gjson.Null && e.Get("param").Type == gjson.Null {
			digests := openAINamedEncryptedDigests(payload, e.Get("message").String())
			return digests, len(digests) > 0
		}
	}
	if code != "invalid_encrypted_content" || strings.TrimSuffix(message, ".") != "The encrypted content could not be verified" {
		return nil, false
	}
	digests, _ := collectOpenAIEncryptedContentDigestsForErrorRaw(payload, message)
	return digests, false
}

func (t *openAIWSInvalidEncryptedTurnTracker) record(rejection []byte) {
	if t == nil || t.markedTargeted {
		return
	}
	digests, targeted := openAIEncryptedLineageEvidence(t.payload, rejection)
	if len(digests) == 0 {
		return
	}
	if targeted || len(t.pending) == 0 {
		t.markedTargeted = targeted
		t.pending = digests
	}
}

func (t *openAIWSInvalidEncryptedTurnTracker) clearPending() {
	if t != nil {
		t.pending = nil
		t.markedTargeted = false
	}
}

func (t *openAIWSInvalidEncryptedTurnTracker) flush() {
	if t == nil || len(t.pending) == 0 {
		return
	}
	t.svc.markOpenAIWSInvalidEncryptedContentLineageForAccount(
		t.groupID, t.sessionHash, t.apiKeyID, t.accountID, t.pending, t.markedTargeted,
	)
	logOpenAIWSModeInfo("%s account_id=%d turn=%d digests=%d targeted=%v", t.logKey, t.accountID, t.turn, len(t.pending), t.markedTargeted)
}

// markOpenAIWSInvalidEncryptedContentLineageFromPayload 在上游以
// invalid_encrypted_content 拒绝 payload 时记录其密文摘要并输出观测日志。
func (s *OpenAIGatewayService) markOpenAIWSInvalidEncryptedContentLineageFromPayload(
	c *gin.Context,
	payload []byte,
	logKey string,
	accountID int64,
	turn int,
	rejection []byte,
) {
	digests, targeted := openAIEncryptedLineageEvidence(payload, rejection)
	if len(digests) == 0 {
		return
	}
	s.markOpenAIWSInvalidEncryptedContentLineageForAccount(
		getOpenAIGroupIDFromContext(c),
		s.openAIWSLineageSessionHashFromContext(c, payload),
		getAPIKeyIDFromContext(c),
		accountID,
		digests,
		targeted,
	)
	logOpenAIWSModeInfo("%s account_id=%d turn=%d digests=%d targeted=%v", logKey, accountID, turn, len(digests), targeted)
}

// stripSessionInvalidEncryptedContentLogged 对 payload 执行会话失效密文剥离并
// 输出观测日志（logKey / logKey+"_skip"），返回（可能已替换的）payload 与剥离
// 项数；未命中或剥离失败时原样返回。
func (s *OpenAIGatewayService) stripSessionInvalidEncryptedContentLogged(
	payload []byte,
	invalid map[string]struct{},
	stripReasoningID bool,
	logKey string,
	accountID int64,
	turn int,
) ([]byte, int) {
	strippedPayload, strippedCount, stripErr := stripOpenAIInvalidEncryptedContentRaw(payload, invalid, stripReasoningID)
	if stripErr != nil {
		logOpenAIWSModeInfo(
			"%s_skip account_id=%d turn=%d reason=strip_error cause=%s",
			logKey,
			accountID,
			turn,
			truncateOpenAIWSLogValue(stripErr.Error(), openAIWSLogValueMaxLen),
		)
		return payload, 0
	}
	if strippedCount > 0 {
		logOpenAIWSModeInfo(
			"%s account_id=%d turn=%d stripped_items=%d",
			logKey,
			accountID,
			turn,
			strippedCount,
		)
	}
	return strippedPayload, strippedCount
}
