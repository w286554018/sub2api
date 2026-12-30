package service

import (
	"context"
	"errors"
	"time"
)

var SiteUsageLocation = time.FixedZone("UTC+8", 8*60*60)

type SiteUsageRow struct {
	Name     string  `json:"name"`
	Claude   float64 `json:"claude"`
	Codex    float64 `json:"codex"`
	Gemini   float64 `json:"gemini"`
	Other    float64 `json:"other"`
	Total    float64 `json:"total"`
	Requests int64   `json:"requests"`
	Images   int64   `json:"images"`
}

type SiteUsageReport struct {
	Group     string         `json:"group"`
	CanSwitch bool           `json:"can_switch"`
	Rows      []SiteUsageRow `json:"rows"`
}

type SiteImageDay struct {
	Date   string `json:"date"`
	Images int64  `json:"images"`
	Site   *int64 `json:"site,omitempty"`
}

type siteUsageReader interface {
	SiteUsageSummary(context.Context, int64, string, time.Time, time.Time) (*SiteUsageReport, error)
	SiteImageCounts(context.Context, int64, bool, time.Time, time.Time) (map[string]SiteImageDay, error)
}

func (s *UsageService) SiteUsageSummary(ctx context.Context, userID int64, admin bool, group string, start, end time.Time) (*SiteUsageReport, error) {
	repo, ok := s.usageRepo.(siteUsageReader)
	if !ok {
		return nil, errors.New("site usage unavailable")
	}
	if !admin {
		group = "auto"
	}
	report, err := repo.SiteUsageSummary(ctx, userID, group, start, end)
	if err != nil {
		return nil, err
	}
	report.CanSwitch = admin
	return report, nil
}

func (s *UsageService) SiteImageDays(ctx context.Context, userID int64, admin bool, now time.Time) ([]SiteImageDay, error) {
	repo, ok := s.usageRepo.(siteUsageReader)
	if !ok {
		return nil, errors.New("site usage unavailable")
	}
	year, month, day := now.In(SiteUsageLocation).Date()
	today := time.Date(year, month, day, 0, 0, 0, 0, SiteUsageLocation)
	counts, err := repo.SiteImageCounts(ctx, userID, admin, today.AddDate(0, 0, -29), today.AddDate(0, 0, 1))
	if err != nil {
		return nil, err
	}
	days := make([]SiteImageDay, 30)
	for index := range days {
		date := today.AddDate(0, 0, -index).Format(time.DateOnly)
		entry := counts[date]
		entry.Date = date
		if !admin {
			entry.Site = nil
		} else if entry.Site == nil {
			entry.Site = new(int64)
		}
		days[index] = entry
	}
	return days, nil
}
