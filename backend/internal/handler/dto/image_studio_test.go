//go:build unit

package dto

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestImageStudioHidesLedgerFromUserUsage(t *testing.T) {
	log := &service.UsageLog{APIKeyID: 31, ImageCount: 1, APIKey: &service.APIKey{Status: "internal", Key: "studio:1:7"}}
	user := UsageLogFromServiceForUser(log, false)
	require.Zero(t, user.APIKeyID)
	require.Nil(t, user.APIKey)
	require.Equal(t, int64(31), log.APIKeyID)
	log.APIKey = &service.APIKey{ID: 31, Status: service.StatusActive}
	require.Equal(t, int64(31), UsageLogFromServiceForUser(log, false).APIKeyID)
}
