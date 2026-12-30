package repository

import (
	"context"
	"database/sql"
	"errors"
)

func (r *autoCreditRepository) StudioBillingID(ctx context.Context, uid int64) (keyID, groupID int64, internal bool, err error) {
	err = r.db.QueryRowContext(ctx, `WITH eligible AS (
		SELECT u.id AS user_id, g.id AS group_id FROM users u
		JOIN groups g ON g.name='image' AND g.deleted_at IS NULL AND g.status='active'
		WHERE u.id=$1 AND u.deleted_at IS NULL AND u.status='active'
		AND g.platform='openai' AND g.allow_image_generation
		AND g.fallback_group_id IS NULL AND g.fallback_group_id_on_invalid_request IS NULL
		AND ((NOT g.is_exclusive AND NOT COALESCE(u.restrict_public_groups,false))
			OR EXISTS (SELECT 1 FROM user_allowed_groups WHERE user_id=u.id AND group_id=g.id))
	), personal AS (
		SELECT k.id,k.group_id FROM api_keys k JOIN eligible USING (user_id,group_id)
		WHERE k.team_id IS NULL AND k.deleted_at IS NULL
		ORDER BY (k.status='active' AND (k.expires_at IS NULL OR k.expires_at>now())
			AND (k.quota=0 OR k.quota_used<k.quota)) DESC, k.id LIMIT 1
	), studio AS (
		INSERT INTO api_keys (user_id,group_id,name,key,status,deleted_at)
		SELECT user_id,group_id,'生图画布','studio:'||group_id::text||':'||user_id::text,'internal',now()
		FROM eligible WHERE NOT EXISTS (SELECT 1 FROM personal)
		ON CONFLICT (key) DO UPDATE SET last_used_at=now()
		WHERE api_keys.status='internal' AND api_keys.user_id=excluded.user_id
		AND api_keys.group_id=excluded.group_id AND api_keys.deleted_at IS NOT NULL
		RETURNING id,group_id
	)
	SELECT id,group_id,false FROM personal UNION ALL SELECT id,group_id,true FROM studio`, uid).Scan(&keyID, &groupID, &internal)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, false, nil
	}
	return
}
