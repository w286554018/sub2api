package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBalanceForecastNotification(t *testing.T) {
	svc := NewNotificationEmailService(newNotificationEmailMemorySettingRepo(), nil)
	events := make(map[string]NotificationEmailEventInfo)
	for _, event := range svc.ListEventInfos() {
		events[event.Event] = event
	}
	require.Contains(t, events, NotificationEmailEventBalanceLow)
	require.Contains(t, events, NotificationEmailEventBalanceForecast)
	require.True(t, events[NotificationEmailEventBalanceForecast].Optional)

	for _, locale := range []string{notificationEmailDefaultLocale, notificationEmailLocaleChinese} {
		t.Run(locale, func(t *testing.T) {
			preview, err := svc.PreviewTemplate(t.Context(), NotificationEmailPreviewInput{
				Event:     NotificationEmailEventBalanceForecast,
				Locale:    locale,
				Variables: map[string]string{"hours_remaining": "7.5"},
			})
			require.NoError(t, err)
			require.Contains(t, preview.Subject, "7.5")
			require.Contains(t, preview.HTML, "7.5")
			low, err := svc.GetTemplate(t.Context(), NotificationEmailEventBalanceLow, locale)
			require.NoError(t, err)
			require.NotContains(t, low.Placeholders, "hours_remaining")
		})
	}
}
