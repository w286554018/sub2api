package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type siteSummaryStub struct {
	service.UsageLogRepository
	userID     int64
	group      string
	start, end time.Time
	admin      bool
}

func (repo *siteSummaryStub) SiteUsageSummary(_ context.Context, id int64, group string, start, end time.Time) (*service.SiteUsageReport, error) {
	repo.userID, repo.group, repo.start, repo.end = id, group, start, end
	return &service.SiteUsageReport{Group: "vip", Rows: []service.SiteUsageRow{}}, nil
}

func (repo *siteSummaryStub) SiteImageCounts(_ context.Context, id int64, admin bool, start, end time.Time) (map[string]service.SiteImageDay, error) {
	repo.userID, repo.admin, repo.start, repo.end = id, admin, start, end
	total := int64(21)
	return map[string]service.SiteImageDay{start.Format(time.DateOnly): {Images: 4, Site: &total}}, nil
}

func TestSiteSummaryScopeAndDates(t *testing.T) {
	const dates = "start=2024-01-01&end=2024-12-31"
	run := func(role, query string) (*siteSummaryStub, *httptest.ResponseRecorder) {
		repo := &siteSummaryStub{}
		handler := NewUsageHandler(service.NewUsageService(repo, nil, nil, nil), nil, nil, nil, nil)
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		if role != "" {
			ctx.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 42})
			ctx.Set(string(middleware.ContextKeyUserRole), role)
		}
		ctx.Request = httptest.NewRequest(http.MethodGet, "/usage/site-summary?"+query, nil)
		handler.SiteSummary(ctx)
		return repo, recorder
	}
	_, unauthenticated := run("", dates)
	require.Equal(t, 401, unauthenticated.Code)
	for _, group := range []string{"all", "vip", "default"} {
		repo, response := run(service.RoleUser, dates+"&group="+group)
		require.Equal(t, 403, response.Code)
		require.Zero(t, repo.userID)
	}
	repo, response := run(service.RoleUser, dates+"&group=auto&user_id=9&timezone=UTC")
	require.Equal(t, 200, response.Code)
	require.Equal(t, int64(42), repo.userID)
	require.Equal(t, "auto", repo.group)
	require.Equal(t, "2023-12-31T16:00:00Z", repo.start.UTC().Format(time.RFC3339))
	require.Equal(t, 366*24*time.Hour, repo.end.Sub(repo.start))
	require.Contains(t, response.Body.String(), `"can_switch":false`)
	for _, query := range []string{dates + "&group=bad", "start=2024-01-01&end=2025-01-01", "start=2024-01-02&end=2024-01-01", "start=bad"} {
		_, bad := run(service.RoleAdmin, query)
		require.Equal(t, 400, bad.Code)
	}
	repo, response = run(service.RoleAdmin, dates+"&group=auto")
	require.Equal(t, "vip", repo.group)
	require.Equal(t, 200, response.Code)
	_, legacy := run(service.RoleUser, dates)
	require.Contains(t, legacy.Body.String(), `"data":[]`)
	repo, response = run(service.RoleSuperAdmin, dates+"&group=all")
	require.Equal(t, 200, response.Code)
	require.Equal(t, "all", repo.group)
	require.Contains(t, response.Body.String(), `"can_switch":true`)
	for _, role := range []string{service.RoleObserver, service.RoleUser, service.RoleAdmin} {
		repo, response := run(role, "view=images&group=all&user_id=9")
		require.Equal(t, 200, response.Code)
		require.Equal(t, int64(42), repo.userID)
		require.Equal(t, role == service.RoleAdmin, repo.admin)
		require.Equal(t, 30*24*time.Hour, repo.end.Sub(repo.start))
		var result struct{ Data []service.SiteImageDay }
		require.NoError(t, json.Unmarshal(response.Body.Bytes(), &result))
		require.Len(t, result.Data, 30)
		require.Equal(t, repo.end.AddDate(0, 0, -1).Format(time.DateOnly), result.Data[0].Date)
		require.Equal(t, int64(4), result.Data[29].Images)
		if repo.admin {
			require.Equal(t, int64(0), *result.Data[0].Site)
			require.Equal(t, int64(21), *result.Data[29].Site)
		} else {
			require.NotContains(t, response.Body.String(), `"site"`)
		}
	}
}
