//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type studioBalanceRepo struct {
	AutoCreditRepository
	balance  string
	postpaid bool
}

func (r *studioBalanceRepo) CreditUserBalance(context.Context, int64) (*string, error) {
	return &r.balance, nil
}

func (r *studioBalanceRepo) IsPostpaid(_ context.Context, uid int64) (bool, error) {
	return uid == 7 && r.postpaid, nil
}

func TestImageStudioInternalBalanceAdmission(t *testing.T) {
	ctx := context.Background()
	repo := &studioBalanceRepo{balance: "0.05"}
	billing := &BillingCacheService{cfg: &config.Config{RunMode: config.RunModeStandard}, autoCredit: repo}
	user := &User{ID: 7, Status: StatusActive, Balance: 10}
	key := &APIKey{ID: 31, UserID: 7, User: user, Status: StatusActive, studioBilling: true}
	require.NoError(t, billing.checkBalanceEligibility(ctx, user, key))
	_, err := billing.ReserveFixedCharge(ctx, user, key, nil, nil, 0.17)
	require.ErrorIs(t, err, ErrInsufficientBalance)
	repo.balance = "0"
	require.ErrorIs(t, billing.checkBalanceEligibility(ctx, user, key), ErrInsufficientBalance)
	repo.balance = "-1"
	require.ErrorIs(t, billing.checkBalanceEligibility(ctx, user, key), ErrInsufficientBalance)
	repo.postpaid = true
	require.NoError(t, billing.checkBalanceEligibility(ctx, user, key))
	_, err = billing.ReserveFixedCharge(ctx, user, key, nil, nil, 0.17)
	require.NoError(t, err)
	key.UserID = 8
	require.ErrorIs(t, billing.checkBalanceEligibility(ctx, user, key), ErrStudioAccessDenied)
}
