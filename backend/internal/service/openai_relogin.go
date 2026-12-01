package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
)

// OpenAIReloginService owns explicit 2FA imports and the shared remote login
// transport. It has no periodic inspection, account recovery or plaintext
// password enrollment.
type OpenAIReloginService struct {
	settings   SettingRepository
	httpClient *http.Client
	loginMu    sync.Mutex
	logins     map[string]*OpenAITwoFALoginJob
}

func NewOpenAIReloginService(settings SettingRepository) *OpenAIReloginService {
	return &OpenAIReloginService{settings: settings, httpClient: &http.Client{}}
}
func (s *OpenAIReloginService) Stop() { s.clearTwoFALogins() }

type OpenAIReloginCredentials struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	MFASecret string `json:"mfa_secret"`
}

func (s *OpenAIReloginService) relogin(ctx context.Context, cfg OpenAIReloginConfig, entry OpenAIReloginCredentials) (map[string]any, error) {
	payload := map[string]any{
		"action":     "start",
		"email":      entry.Email,
		"auth_mode":  "password_2fa",
		"password":   entry.Password,
		"mfa_secret": entry.MFASecret,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, errors.New("重登请求构造失败")
	}
	reqCtx, cancel := context.WithTimeout(ctx, 25*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, cfg.ReloginEndpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	applyGuardRequestHeaders(req, cfg.ReloginEndpoint, "relogin", cfg.ReloginHeaders)
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, errors.New(guardHTTPErrorCode(reqCtx, err))
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("重登接口返回 HTTP %d", resp.StatusCode)
	}
	result, _, err := readGuardResult(reqCtx, resp.Body, 8<<20, 60*time.Second)
	if err != nil {
		return nil, errors.New(guardReadErrorCode(err))
	}
	if credential, ok := result["credential"].(map[string]any); ok {
		if guardText(credential["access_token"]) == "" || guardText(credential["refresh_token"]) == "" || guardText(credential["id_token"]) == "" {
			return nil, errors.New("重登返回的凭据不完整")
		}
		// Re-login providers may return only tokens, leaving the stored plan_type
		// stale when credentials are merged. As in the normal OAuth flow, prefer
		// the new ID token's explicit plan (including Free) over provider metadata.
		// Missing/unparseable claims must not turn an unknown plan into Free.
		if claims, err := openai.ParseIDToken(guardText(credential["id_token"])); err == nil {
			if plan := strings.TrimSpace(claims.GetUserInfo().PlanType); plan != "" {
				credential["plan_type"] = plan
			}
		}
		return credential, nil
	}
	if errorValue, ok := result["error"].(map[string]any); ok {
		code := strings.ToLower(guardText(errorValue["code"]))
		if code == "" {
			code = "relogin_rejected"
		}
		return nil, errors.New(code)
	}
	return nil, errors.New("重登未返回凭据")
}
