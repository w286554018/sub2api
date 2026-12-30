package routes

import (
	"context"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"strings"
	"testing"
)

type billingGroupReader struct{ service.AutoCreditRepository }

func (billingGroupReader) GetPage(context.Context, int64, string, int64) (*service.AutoCreditState, error) {
	return &service.AutoCreditState{}, nil
}

type creditMutationAdmin struct{ service.AdminService }

func (creditMutationAdmin) AuthorizeUserMutation(context.Context, int64, ...int64) error {
	return nil
}

type creditMutationRecorder struct {
	service.AutoCreditRepository
	patches []service.AutoCreditPatch
}

func (repo *creditMutationRecorder) Save(_ context.Context, _, _ int64, patch service.AutoCreditPatch) (*service.AutoCreditState, error) {
	repo.patches = append(repo.patches, patch)
	return &service.AutoCreditState{}, nil
}

func TestVipCreditSaveDistinguishesFixedAdvancesFromPostpaid(t *testing.T) {
	repo := &creditMutationRecorder{}
	users := adminhandler.NewUserHandler(creditMutationAdmin{}, nil, nil, nil, nil, nil, nil)
	users.SetAutoCredit(repo)
	save := func(body string, status int) {
		t.Helper()
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 20})
		c.Set(string(middleware.ContextKeyUserRole), service.RoleAdmin)
		c.Params = gin.Params{{Key: "id", Value: "21"}}
		c.Request = httptest.NewRequest("PUT", "/admin/users/21/auto-credit", strings.NewReader(body))
		users.SaveAutoCredit(c)
		require.Equal(t, status, w.Code, w.Body.String())
	}
	save(`{"version":3,"enabled":true,"threshold":"1.00000001","amount":"5","cap":"20","notify_email":false}`, 200)
	save(`{"version":4,"enabled":true}`, 200)
	save(`{"version":5,"enabled":true,"notify_email":null}`, 400)
	save(`{"version":5,"enabled":true,"postpaid":true}`, 400)
	require.Len(t, repo.patches, 2)
	fixed, vip := repo.patches[0], repo.patches[1]
	require.Nil(t, fixed.Postpaid)
	require.True(t, *fixed.Enabled)
	require.False(t, *fixed.NotifyEmail)
	require.JSONEq(t, `"1.00000001"`, string(fixed.Threshold))
	require.JSONEq(t, `"5"`, string(fixed.Amount))
	require.JSONEq(t, `"20"`, string(fixed.Cap))
	require.True(t, *vip.Postpaid)
	require.Nil(t, vip.Enabled)
}

func TestVipCreditAdminRoles(t *testing.T) {
	for _, role := range []string{service.RoleAdmin, service.RoleSuperAdmin} {
		h := &adminhandler.UserHandler{}
		h.SetAutoCredit(billingGroupReader{})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 20})
		c.Set(string(middleware.ContextKeyUserRole), role)
		c.Params = gin.Params{{Key: "id", Value: "21"}}
		c.Request = httptest.NewRequest("GET", "/admin/users/21/auto-credit", nil)
		h.GetAutoCredit(c)
		require.Equal(t, 200, w.Code, role)
	}
}

func TestVipCreditRoutesDenyNonAdministrators(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	g := r.Group("/admin")
	g.Use(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 20})
		c.Set(string(middleware.ContextKeyUserRole), service.RoleUser)
		c.Next()
	})
	registerUserManagementRoutes(g, &handler.Handlers{Admin: &handler.AdminHandlers{User: &adminhandler.UserHandler{}, UserAttribute: &adminhandler.UserAttributeHandler{}}})
	for _, x := range []struct{ method, path string }{{"GET", "/admin/users/1/auto-credit"}, {"PUT", "/admin/users/1/auto-credit"}, {"POST", "/admin/users/1/auto-credit/2/settle"}} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(x.method, x.path, nil))
		require.Equal(t, 403, w.Code, x.path)
	}
}
