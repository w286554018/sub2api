package repository

import (
	"context"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (r *usageLogRepository) SiteUsageSummary(ctx context.Context, userID int64, group string, start, end time.Time) (*service.SiteUsageReport, error) {
	const query = `
 WITH members AS (
   SELECT u.id, u.username, u.subsite_id, u.role,
          CASE WHEN a.enabled OR p.value = 'true' THEN 'vip' ELSE 'default' END AS tier
   FROM users u
   LEFT JOIN auto_credit_config a ON a.user_id = u.id
   LEFT JOIN settings p ON p.key = 'billing.postpaid.' || a.user_id::text
   WHERE u.deleted_at IS NULL
 ), costs AS (
   SELECT user_id, actual_cost, image_count,
          CASE WHEN model_name LIKE '%claude%' THEN 'claude'
               WHEN model_name LIKE '%gemini%' THEN 'gemini'
               WHEN model_name ~ '(gpt|codex|(^|/)o[134](-|$))' THEN 'codex'
               ELSE 'other' END AS family
   FROM (
     SELECT user_id, actual_cost, image_count, LOWER(` + billingRequestedModelExpr + `) AS model_name
     FROM usage_logs WHERE created_at >= $3 AND created_at < $4
   ) logs
 )
 SELECT CASE WHEN $2 = 'auto' THEN viewer.tier ELSE $2 END,
        CASE WHEN TRIM(COALESCE(u.username,'')) = '' OR u.username LIKE '%@%'
             THEN '用户 #' || u.id ELSE u.username END,
        COALESCE(SUM(actual_cost) FILTER (WHERE family = 'claude'),0),
        COALESCE(SUM(actual_cost) FILTER (WHERE family = 'codex'),0),
        COALESCE(SUM(actual_cost) FILTER (WHERE family = 'gemini'),0),
        COALESCE(SUM(actual_cost) FILTER (WHERE family = 'other'),0),
        COALESCE(SUM(actual_cost),0) AS total, COUNT(c.user_id),
        COALESCE(SUM(image_count) FILTER (WHERE image_count > 0),0)
 FROM members viewer
 JOIN members u ON u.subsite_id IS NOT DISTINCT FROM viewer.subsite_id
 LEFT JOIN costs c ON c.user_id = u.id
 WHERE viewer.id = $1 AND (
   ($2 = 'auto' AND u.tier = viewer.tier) OR
   (viewer.role IN ($5, $6) AND ($2 = 'all' OR u.tier = $2))
 )
 GROUP BY u.id, u.username, viewer.tier ORDER BY total DESC, u.id`
	rows, err := r.sql.QueryContext(ctx, query, userID, group, start, end, service.RoleAdmin, service.RoleSuperAdmin)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	report := &service.SiteUsageReport{Group: group, Rows: []service.SiteUsageRow{}}
	for rows.Next() {
		var row service.SiteUsageRow
		if err := rows.Scan(&report.Group, &row.Name, &row.Claude, &row.Codex, &row.Gemini, &row.Other, &row.Total, &row.Requests, &row.Images); err != nil {
			return nil, err
		}
		report.Rows = append(report.Rows, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return report, nil
}

func (r *usageLogRepository) SiteImageCounts(ctx context.Context, userID int64, admin bool, start, end time.Time) (map[string]service.SiteImageDay, error) {
	const query = `
 SELECT TO_CHAR(ul.created_at AT TIME ZONE 'Asia/Shanghai','YYYY-MM-DD'),
        COALESCE(SUM(ul.image_count) FILTER (WHERE ul.user_id=$1),0),
        CASE WHEN $2 AND viewer.role IN ($5, $6) THEN SUM(ul.image_count) END
 FROM usage_logs ul
 JOIN users u ON u.id=ul.user_id AND u.deleted_at IS NULL
 JOIN users viewer ON viewer.id=$1 AND viewer.deleted_at IS NULL AND u.subsite_id IS NOT DISTINCT FROM viewer.subsite_id
 WHERE (($2 AND viewer.role IN ($5, $6)) OR ul.user_id=$1) AND ul.created_at >= $3 AND ul.created_at < $4 AND ul.image_count>0
 GROUP BY 1, viewer.role`
	rows, err := r.sql.QueryContext(ctx, query, userID, admin, start, end, service.RoleAdmin, service.RoleSuperAdmin)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	counts := make(map[string]service.SiteImageDay)
	for rows.Next() {
		var day service.SiteImageDay
		if err := rows.Scan(&day.Date, &day.Images, &day.Site); err != nil {
			return nil, err
		}
		counts[day.Date] = day
	}
	return counts, rows.Err()
}
