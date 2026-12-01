//go:build unit

package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/accounttimer"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type timerRouteUsers struct {
	service.UserRepository
	user service.User
}

func (r *timerRouteUsers) GetByID(_ context.Context, id int64) (*service.User, error) {
	if id != r.user.ID {
		return nil, service.ErrUserNotFound
	}
	user := r.user
	return &user, nil
}

func (*timerRouteUsers) GetUserAvatar(context.Context, int64) (*service.UserAvatar, error) {
	return nil, nil
}

type timerRouteAdmin struct {
	service.AdminService
	timers  *timerRouteRepository
	lookups int
}

func (a *timerRouteAdmin) SchedulableTimers() accounttimer.Repository {
	a.lookups++
	return a.timers
}

type timerRouteRepository struct {
	accounttimer.Repository
	listedAccounts []int64
	saves          []timerRouteSave
}

type timerRouteSave struct {
	accountID, actorID int64
	action             string
}

func (r *timerRouteRepository) List(_ context.Context, accountID int64) (accounttimer.Snapshot, error) {
	r.listedAccounts = append(r.listedAccounts, accountID)
	return accounttimer.Snapshot{Tasks: []accounttimer.Task{}}, nil
}

func (r *timerRouteRepository) Save(_ context.Context, accountID, actorID int64, req accounttimer.SaveRequest) (accounttimer.Task, error) {
	r.saves = append(r.saves, timerRouteSave{accountID, actorID, req.Action})
	return accounttimer.Task{AccountID: accountID, Action: req.Action}, nil
}

func TestRegisteredSchedulableTimerRoutesAuthorizeJWT(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{JWT: config.JWTConfig{Secret: "timer-routes-test-signing-key", ExpireHour: 1}}
	auth := service.NewAuthService(nil, nil, nil, nil, cfg, nil, nil, nil, nil, nil, nil, nil, nil)
	const path = "/api/v1/admin/accounts/7/schedulable-timers"

	for _, tc := range []struct {
		role    string
		actorID int64
		status  int
	}{
		{service.RoleAdmin, 17, http.StatusOK},
		{service.RoleSuperAdmin, 21, http.StatusOK},
		{service.RoleObserver, 24, http.StatusForbidden},
	} {
		t.Run(tc.role, func(t *testing.T) {
			user := service.User{ID: tc.actorID, Email: tc.role + "@example.invalid", Role: tc.role, Status: service.StatusActive}
			users := service.NewUserService(&timerRouteUsers{user: user}, nil, nil, nil)
			token, err := auth.GenerateToken(t.Context(), &user)
			require.NoError(t, err)

			repo := &timerRouteRepository{}
			admin := &timerRouteAdmin{timers: repo}
			accounts := adminhandler.NewAccountHandler(admin, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
			router := gin.New()
			pass := func(c *gin.Context) { c.Next() }
			RegisterAdminRoutes(router.Group("/api/v1"), &handler.Handlers{Admin: &handler.AdminHandlers{Account: accounts}},
				middleware.NewAdminAuthMiddleware(auth, users, nil, nil), middleware.AuditLogMiddleware(pass), middleware.StepUpAuthMiddleware(pass), nil, nil)

			for _, request := range []struct{ method, body string }{
				{http.MethodGet, ""},
				{http.MethodPost, `{"mode":"relative","hours":1,"timezone":"UTC","action":"open","expected_version":0}`},
			} {
				req := httptest.NewRequest(request.method, path, strings.NewReader(request.body))
				req.Header.Set("Authorization", "Bearer "+token)
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)
				require.Equal(t, tc.status, w.Code, "%s %s", request.method, w.Body.String())
			}

			if tc.status == http.StatusForbidden {
				require.Zero(t, admin.lookups)
				require.Empty(t, repo.listedAccounts)
				require.Empty(t, repo.saves)
				return
			}
			require.Equal(t, []int64{7}, repo.listedAccounts)
			require.Equal(t, []timerRouteSave{{accountID: 7, actorID: tc.actorID, action: "open"}}, repo.saves)
		})
	}
}
