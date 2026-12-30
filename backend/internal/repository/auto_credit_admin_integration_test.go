//go:build vipcreditintegration

package repository_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func adminCreditDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("VIP_CREDIT_TEST_DSN")
	require.NotEmpty(t, dsn)
	db, e := sql.Open("postgres", dsn)
	require.NoError(t, e)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, repository.ApplyMigrations(context.Background(), db))
	return db
}

func adminCreditUser(t *testing.T, db *sql.DB, role string) int64 {
	t.Helper()
	var id int64
	require.NoError(t, db.QueryRow(`INSERT INTO users(email,password_hash,balance,role) VALUES($1,'test-only',0,$2) RETURNING id`, fmt.Sprintf("vip-admin-%d@example.invalid", time.Now().UnixNano()), role).Scan(&id))
	return id
}

func TestVipCreditAdminAPIWithRealRepository(t *testing.T) {
	db := adminCreditDB(t)
	uid := adminCreditUser(t, db, service.RoleUser)
	adminID := adminCreditUser(t, db, service.RoleAdmin)
	client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
	users := repository.NewUserRepository(client, db)
	admin := service.NewAdminService(nil, users, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, client, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	h := adminhandler.NewUserHandler(admin, nil, nil, nil, nil, nil, nil)
	h.SetAutoCredit(repository.NewAutoCreditRepository(db))
	actorID, role := uid, service.RoleUser
	engine := gin.New()
	engine.Use(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: actorID})
		c.Set(string(middleware.ContextKeyUserRole), role)
		c.Next()
	})
	engine.GET("/users/:id/auto-credit", h.GetAutoCredit)
	engine.PUT("/users/:id/auto-credit", h.SaveAutoCredit)
	engine.POST("/users/:id/auto-credit/:entry_id/settle", h.SettleAutoCredit)
	call := func(method, path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		engine.ServeHTTP(w, r)
		return w
	}
	path := fmt.Sprintf("/users/%d/auto-credit", uid)
	require.Equal(t, 403, call("GET", path, "").Code)
	require.Equal(t, 403, call("PUT", path, `{}`).Code)
	actorID, role = adminID, service.RoleAdmin
	adminPath := fmt.Sprintf("/users/%d/auto-credit", adminID)
	require.Equal(t, 403, call("PUT", adminPath, `{"version":0,"enabled":true}`).Code)
	for _, invalid := range []string{"null", `"true"`, "1", "{}"} {
		require.Equal(t, 400, call("PUT", path, `{"version":0,"notify_email":`+invalid+`}`).Code)
	}
	require.Equal(t, 400, call("PUT", path, `{"enabled":true}`).Code)
	require.Equal(t, 400, call("PUT", path, `{"version":0,"threshold":"0"}`).Code)
	saved := call("PUT", path, `{"version":0,"enabled":true,"notify_email":true,"threshold":"1","amount":"5.00000001","cap":"10.00000002"}`)
	require.Equal(t, 200, saved.Code, saved.Body.String())
	require.Equal(t, 409, call("PUT", path, `{"version":0,"enabled":false}`).Code)
	_, err := repository.NewAutoCreditRepository(db).Evaluate(context.Background(), uid)
	require.NoError(t, err)
	got := call("GET", path+"?status=pending", "")
	require.Equal(t, 200, got.Code)
	var envelope struct {
		Data service.AutoCreditState `json:"data"`
	}
	require.NoError(t, json.Unmarshal(got.Body.Bytes(), &envelope))
	require.True(t, envelope.Data.Config.NotifyEmail)
	require.True(t, envelope.Data.Config.Enabled)
	require.False(t, envelope.Data.Config.Postpaid)
	require.Equal(t, "5.00000001", envelope.Data.Outstanding)
	require.Len(t, envelope.Data.Entries, 1)
	settle := fmt.Sprintf("%s/%d/settle", path, envelope.Data.Entries[0].ID)
	otherID := adminCreditUser(t, db, service.RoleUser)
	wrongTarget := fmt.Sprintf("/users/%d/auto-credit/%d/settle", otherID, envelope.Data.Entries[0].ID)
	require.Equal(t, 400, call("POST", wrongTarget, `{"confirm":true}`).Code)
	require.Equal(t, 400, call("POST", settle, `{"confirm":false}`).Code)
	require.Equal(t, 200, call("POST", settle, `{"confirm":true}`).Code)
	require.Equal(t, 200, call("POST", settle, `{"confirm":true}`).Code)
	var balance string
	require.NoError(t, db.QueryRow(`SELECT balance::text FROM users WHERE id=$1`, uid).Scan(&balance))
	require.Equal(t, "5.00000001", balance)
	var settlements int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM auto_credit_audit WHERE user_id=$1 AND actor_id=$2 AND action='settle'`, uid, adminID).Scan(&settlements))
	require.Equal(t, 1, settlements)
}
