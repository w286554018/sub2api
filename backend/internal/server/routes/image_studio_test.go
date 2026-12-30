//go:build unit

package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type studioKeyRepo struct{ *unionKeys }

func (repo *studioKeyRepo) GetKeyAndOwnerID(_ context.Context, id int64) (string, int64, error) {
	return repo.key.Key, repo.key.UserID, nil
}

type studioBillingFixture struct {
	service.AutoCreditRepository
	internal bool
	postpaid bool
}

func (repo *studioBillingFixture) IsPostpaid(_ context.Context, uid int64) (bool, error) {
	return repo.postpaid && uid == 7, nil
}
func (repo *studioBillingFixture) StudioBillingID(_ context.Context, uid int64) (int64, int64, bool, error) {
	if repo.internal {
		return 31, 1, true, nil
	}
	return 10, 1, false, nil
}

type studioUsers struct {
	service.UserRepository
	balance float64
}

func (repo *studioUsers) GetByID(_ context.Context, uid int64) (*service.User, error) {
	return &service.User{ID: uid, Status: service.StatusActive, Balance: repo.balance}, nil
}

func TestImageStudioUsesAPIKeyUpstreamAndRecordsOwnerUsage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fixture := newUnionFixture()
	group := fixture.key.Group
	group.Name = "image"
	group.AllowImageGeneration = true
	group.ImageCountBilling = true
	price := 0.17
	group.ImagePrice1K, group.ImagePrice2K, group.ImagePrice4K = &price, &price, &price
	cfg := &config.Config{RunMode: config.RunModeSimple, Gateway: config.GatewayConfig{MaxBodySize: 1 << 20, TextMaxBodySize: 1 << 20}}
	keys := service.NewAPIKeyService(&unionKeys{key: fixture.key}, &studioUsers{balance: 10}, fixture.groups, fixture.subs, fixture.rates, nil, cfg)
	keys.SetAutoCredit(&studioBillingFixture{internal: true}, nil)
	accounts := compatibleImagesAccounts{accounts: []service.Account{{ID: 42, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, GroupIDs: []int64{group.ID}, Status: service.StatusActive, Schedulable: true, Credentials: map[string]any{"api_key": "fixture-upstream", "base_url": "https://compatible.example/v1", "model_mapping": map[string]any{"gpt-image-2": "gpt-image-2"}}}}}
	upstream, usage := &compatibleImagesUpstream{}, &compatibleImagesUsage{}
	cache := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(cache.Stop)
	gateway := service.NewOpenAIGatewayService(accounts, nil, usage, nil, nil, nil, nil, nil, cfg, nil, nil, service.NewBillingService(cfg, nil), nil, cache, upstream, &service.DeferredService{}, nil, nil, nil, nil, nil, nil, nil)
	images := handler.NewOpenAIGatewayHandler(gateway, service.NewConcurrencyService(nil), cache, keys, nil, nil, nil, nil, nil, cfg)
	router := gin.New()
	const prefix = "/api/v1/image-studio/images"
	studio := router.Group(prefix, func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
		c.Next()
	})
	RegisterImageStudioRoutes(studio, &handler.Handlers{Gateway: &handler.GatewayHandler{}, OpenAIGateway: images}, middleware.NewAPIKeyAuthMiddleware(keys, nil, cfg), keys, nil, nil, cfg)
	req := httptest.NewRequest(http.MethodPost, prefix+"/generations", strings.NewReader(`{"prompt":"draw","n":12,"user_id":8}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer session")
	result := httptest.NewRecorder()
	router.ServeHTTP(result, req)
	require.Equal(t, http.StatusOK, result.Code, result.Body.String())
	require.Contains(t, result.Body.String(), "aW1hZ2U=")
	require.Equal(t, []int64{42}, upstream.accountIDs)
	require.Len(t, usage.logs, 1)
	require.Equal(t, int64(7), usage.logs[0].UserID)
	require.Equal(t, int64(31), usage.logs[0].APIKeyID)
	require.Equal(t, 1, usage.logs[0].ImageCount)
	require.InDelta(t, price, usage.logs[0].ActualCost, 1e-9)
}

func TestImageStudioUsesPersonalBillingAndGatewayPolicy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fixture := newUnionFixture()
	fixture.key.Group.Name = "image"
	fixture.key.Group.AllowImageGeneration = true
	fixture.key.Group.ModelAllowlist = service.GroupModelAllowlist{Enabled: true, Models: []string{"allowed"}}
	fixture.key.Key = "owner-secret"
	repo := &studioKeyRepo{&unionKeys{key: fixture.key}}
	cfg := &config.Config{RunMode: config.RunModeStandard, Gateway: config.GatewayConfig{MaxBodySize: 1 << 20, TextMaxBodySize: 1 << 20}}
	users := &studioUsers{balance: -1}
	keys := service.NewAPIKeyService(repo, users, fixture.groups, fixture.subs, fixture.rates, nil, cfg)
	billing := &studioBillingFixture{internal: true, postpaid: true}
	keys.SetAutoCredit(billing, nil)
	handlers := &handler.Handlers{Gateway: &handler.GatewayHandler{}, OpenAIGateway: &handler.OpenAIGatewayHandler{}}
	router := gin.New()
	const prefix = "/api/v1/image-studio/images"
	var admitted *service.APIKey
	studio := router.Group(prefix, func(c *gin.Context) {
		if c.GetHeader("Authorization") == "Bearer session" {
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
		}
		c.Next()
		admitted, _ = middleware.GetAPIKeyFromContext(c)
	})
	RegisterImageStudioRoutes(studio, handlers, middleware.NewAPIKeyAuthMiddleware(keys, nil, cfg), keys, nil, nil, cfg)
	request := func(path, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, prefix+path, strings.NewReader(`{"model":"gpt-image-2","prompt":"sky"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", token)
		req.Header.Set("X-API-Key", "other-secret")
		result := httptest.NewRecorder()
		router.ServeHTTP(result, req)
		require.NotContains(t, result.Body.String(), "secret")
		require.NotContains(t, result.Body.String(), "api_key_id")
		require.NotContains(t, result.Body.String(), "studio:")
		return result
	}
	const session = "Bearer session"
	const generations = "/generations"
	require.Equal(t, 401, request(generations, "").Code)
	require.Equal(t, 400, request("/edits", session).Code)
	for _, internal := range []bool{true, false} {
		billing.internal = internal
		result := request(generations, session)
		require.Equal(t, 404, result.Code, result.Body.String())
		require.Contains(t, result.Body.String(), "gpt-image-2")
		require.NotNil(t, admitted)
		require.Equal(t, int64(7), admitted.UserID)
		require.Equal(t, []int64{1}, admitted.ConfiguredGroupIDs())
		require.Equal(t, internal, admitted.IsStudioBilling())
		if internal {
			require.Equal(t, int64(31), admitted.ID)
		} else {
			require.Equal(t, int64(10), admitted.ID)
		}
	}
	fixture.key.Quota, fixture.key.QuotaUsed = 1, 1
	require.Equal(t, 403, request(generations, session).Code)
	fixture.key.QuotaUsed = 0
	fixture.key.Status = "disabled"
	require.Equal(t, 403, request(generations, session).Code)
	fixture.key.Status = service.StatusActive
	billing.postpaid = false
	require.Equal(t, 404, request(generations, session).Code)
	fixture.key.UserID = 8
	require.Equal(t, 403, request(generations, session).Code)
	billing.internal = true
	for _, balance := range []float64{-1, 0} {
		users.balance = balance
		denied := request(generations, session)
		require.Equal(t, 403, denied.Code)
		require.Contains(t, denied.Body.String(), "INSUFFICIENT_BALANCE")
	}
	users.balance = 10
	require.Equal(t, 404, request(generations, session).Code)
	billing.postpaid = true
	fixture.key.Group.AllowImageGeneration = false
	require.Equal(t, 403, request(generations, session).Code)
}
