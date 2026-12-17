package admin

import (
	"context"
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// AdminAPIKeyHandler handles admin API key management
type AdminAPIKeyHandler struct {
	adminService service.AdminService
	keyRepo      service.APIKeyRepository
	userService  *service.UserService
	totpService  *service.TotpService
	auditService *service.AuditLogService
	settings     *service.SettingService
}

// NewAdminAPIKeyHandler creates a new admin API key handler
func NewAdminAPIKeyHandler(adminService service.AdminService, keyRepo service.APIKeyRepository, userService *service.UserService, totpService *service.TotpService, auditService *service.AuditLogService, settings *service.SettingService) *AdminAPIKeyHandler {
	return &AdminAPIKeyHandler{
		adminService: adminService,
		keyRepo:      keyRepo,
		userService:  userService,
		totpService:  totpService,
		auditService: auditService,
		settings:     settings,
	}
}

type adminAPIKeyLister interface {
	ListForAdmin(context.Context, pagination.PaginationParams, string, int64, string) ([]service.APIKey, *pagination.PaginationResult, error)
}

func (h *AdminAPIKeyHandler) List(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if role, _ := middleware.GetUserRoleFromContext(c); !service.IsAdminRole(role) {
		response.Forbidden(c, "Administrator required")
		return
	}
	page, pageSize := response.ParsePagination(c)
	search := strings.TrimSpace(c.Query("search"))
	if len(search) > 100 {
		response.BadRequest(c, "Search is too long")
		return
	}
	var userID int64
	if value := c.Query("user_id"); value != "" {
		var err error
		userID, err = strconv.ParseInt(value, 10, 64)
		if err != nil || userID <= 0 {
			response.BadRequest(c, "Invalid user ID")
			return
		}
	}
	lister, ok := h.keyRepo.(adminAPIKeyLister)
	if !ok {
		response.InternalError(c, "API key listing unavailable")
		return
	}
	keys, result, err := lister.ListForAdmin(c.Request.Context(), pagination.PaginationParams{Page: page, PageSize: pageSize}, search, userID, c.Query("status"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]dto.APIKey, 0, len(keys))
	for i := range keys {
		out = append(out, *dto.APIKeyFromService(&keys[i]))
	}
	response.Paginated(c, out, result.Total, page, pageSize)
}

// Reveal is intentionally a POST: each view/copy request is independently
// audited. The global optional step-up switch never disables this check.
func (h *AdminAPIKeyHandler) Reveal(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	role, _ := middleware.GetUserRoleFromContext(c)
	if !service.IsAdminRole(role) {
		response.Forbidden(c, "Administrator required")
		return
	}
	keyID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || keyID <= 0 {
		response.BadRequest(c, "Invalid API key ID")
		return
	}
	var req struct {
		Purpose string `json:"purpose" binding:"required,oneof=view copy"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Purpose must be view or copy")
		return
	}
	middleware.SetAuditAction(c, "admin.api_keys."+req.Purpose)
	if h.userService == nil || h.totpService == nil || h.adminService == nil {
		response.InternalError(c, "Verification unavailable")
		return
	}
	if !middleware.EnforceStepUpAlways(c, h.totpService, h.userService) {
		return
	}
	key, err := h.keyRepo.GetByID(c.Request.Context(), keyID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if !authorizeTargetUserMutation(c, h.adminService, key.UserID) {
		return
	}
	middleware.SetAuditExtra(c, map[string]any{"target_user_id": key.UserID})
	subject, _ := middleware.GetAuthSubjectFromContext(c)
	entry := &service.AuditLog{
		ActorUserID: &subject.UserID, ActorEmail: c.GetString(middleware.ContextKeyAuthEmail),
		ActorRole: role, AuthMethod: service.AuditAuthMethodJWT,
		Action: "admin.api_keys." + req.Purpose, Method: c.Request.Method, Path: c.FullPath(),
		ClientIP: middleware.SecurityClientIP(c), UserAgent: c.Request.UserAgent(), StatusCode: 200,
		Extra: map[string]any{"api_key_id": key.ID, "target_user_id": key.UserID, "purpose": req.Purpose},
	}
	if err := h.auditService.RecordRequired(c.Request.Context(), entry); err != nil {
		response.Error(c, 503, "Audit storage unavailable; key was not disclosed")
		return
	}
	middleware.SkipAudit(c) // Successful disclosure was already durably recorded.
	response.Success(c, gin.H{"id": key.ID, "key": key.Key})
}

// AdminUpdateAPIKeyGroupRequest represents the request to update an API key.
type AdminUpdateAPIKeyGroupRequest struct {
	GroupIDs            *[]int64           `json:"group_ids"`
	GroupID             *int64             `json:"group_id"`               // nil=不修改, 0=解绑, >0=绑定到目标分组
	ResetRateLimitUsage *bool              `json:"reset_rate_limit_usage"` // true=重置 5h/1d/7d 限速用量
	ModelMapping        *map[string]string `json:"model_mapping"`
	ReasoningEffort     *string            `json:"reasoning_effort"`
	ContextTokenLimit   *int               `json:"context_token_limit"`
	AllowLongContext    *bool              `json:"allow_long_context"`
	AllowedAccountIDs   *[]int64           `json:"allowed_account_ids"`
}

// UpdateGroup handles updating an API key's admin-managed fields.
// PUT /api/v1/admin/api-keys/:id
func (h *AdminAPIKeyHandler) UpdateGroup(c *gin.Context) {
	keyID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || keyID <= 0 {
		response.BadRequest(c, "Invalid API key ID")
		return
	}

	var req AdminUpdateAPIKeyGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if req.GroupIDs != nil {
		ids := *req.GroupIDs
		if len(ids) > 1 || (req.GroupID != nil && len(ids) == 1 && *req.GroupID != ids[0]) {
			if h.settings != nil {
				enabled, err := h.settings.APIKeyMultiGroupEnabled(c.Request.Context())
				if err != nil {
					response.ErrorFrom(c, err)
					return
				}
				if !enabled {
					response.ErrorFrom(c, service.ErrAPIKeyMultiGroupDisabled)
					return
				}
			}
			response.BadRequest(c, "Admin API key editing accepts only one primary group")
			return
		}
		if len(ids) == 1 {
			req.GroupID = &ids[0]
		} else if req.GroupID == nil {
			unbind := int64(0)
			req.GroupID = &unbind
		}
	}
	input := service.AdminUpdateAPIKeySettingsInput{
		GroupID:             req.GroupID,
		AllowedAccountIDs:   req.AllowedAccountIDs,
		ModelMapping:        req.ModelMapping,
		ReasoningEffort:     req.ReasoningEffort,
		AllowLongContext:    req.AllowLongContext,
		ContextTokenLimit:   req.ContextTokenLimit,
		ResetRateLimitUsage: req.ResetRateLimitUsage != nil && *req.ResetRateLimitUsage,
	}
	hasModelPolicy := req.AllowedAccountIDs != nil || req.ContextTokenLimit != nil || req.ModelMapping != nil || req.ReasoningEffort != nil || req.AllowLongContext != nil
	if err := input.Validate(); err != nil {
		response.ErrorFrom(c, err)
		return
	}

	var resetKey *service.APIKey
	if input.ResetRateLimitUsage && !hasModelPolicy {
		resetKey, err = h.adminService.AdminResetAPIKeyRateLimitUsage(c.Request.Context(), getAdminIDFromContext(c), keyID)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
	}

	var result *service.AdminUpdateAPIKeyGroupIDResult
	if hasModelPolicy {
		result, err = h.adminService.AdminUpdateAPIKeySettings(c.Request.Context(), getAdminIDFromContext(c), keyID, input)
	} else {
		result, err = h.adminService.AdminUpdateAPIKeyGroupID(c.Request.Context(), getAdminIDFromContext(c), keyID, req.GroupID)
	}
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if resetKey != nil && req.GroupID == nil && !hasModelPolicy {
		result.APIKey = resetKey
	}

	resp := struct {
		APIKey                 *dto.AdminAPIKey `json:"api_key"`
		AutoGrantedGroupAccess bool             `json:"auto_granted_group_access"`
		GrantedGroupID         *int64           `json:"granted_group_id,omitempty"`
		GrantedGroupName       string           `json:"granted_group_name,omitempty"`
	}{
		APIKey:                 dto.APIKeyFromServiceAdmin(result.APIKey),
		AutoGrantedGroupAccess: result.AutoGrantedGroupAccess,
		GrantedGroupID:         result.GrantedGroupID,
		GrantedGroupName:       result.GrantedGroupName,
	}
	response.Success(c, resp)
}
