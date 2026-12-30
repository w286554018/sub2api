package service

import (
	"context"
	"errors"
)

type studioBillingRepository interface {
	StudioBillingID(context.Context, int64) (int64, int64, bool, error)
}

var ErrStudioAccessDenied = errors.New("image studio access denied")

func (key *APIKey) IsStudioBilling() bool {
	return key != nil && key.studioBilling
}

func (s *APIKeyService) StudioKey(ctx context.Context, uid int64) (*APIKey, error) {
	repo, ok := s.autoCredit.(studioBillingRepository)
	if !ok {
		return nil, errors.New("studio billing unavailable")
	}
	if uid <= 0 {
		return nil, ErrStudioAccessDenied
	}
	kid, gid, internal, err := repo.StudioBillingID(ctx, uid)
	if err != nil {
		return nil, err
	}
	if kid <= 0 || gid <= 0 {
		return nil, ErrStudioAccessDenied
	}
	group, err := s.groupRepo.GetByID(ctx, gid)
	if err != nil {
		return nil, err
	}
	if group == nil || group.ID != gid || !group.IsActive() || group.Name != "image" || group.Platform != PlatformOpenAI || !GroupAllowsImageGeneration(group) ||
		group.FallbackGroupID != nil || group.FallbackGroupIDOnInvalidRequest != nil {
		return nil, ErrStudioAccessDenied
	}
	if !internal {
		credential, owner, err := s.apiKeyRepo.GetKeyAndOwnerID(ctx, kid)
		if err != nil {
			return nil, err
		}
		if owner != uid {
			return nil, ErrStudioAccessDenied
		}
		key, err := s.GetByKeyUncached(ctx, credential)
		if err != nil {
			return nil, err
		}
		if key == nil || key.ID != kid || key.User == nil || key.User.ID != uid || key.UserID != uid || key.TeamID != nil || key.GroupID == nil || *key.GroupID != gid ||
			key.Key == "" || !key.IsActive() || key.IsExpired() || key.IsQuotaExhausted() {
			return nil, ErrStudioAccessDenied
		}
		key.GroupIDs = []int64{gid}
		key.Group = group
		return key, nil
	}
	user, err := s.userRepo.GetByID(ctx, uid)
	if err != nil {
		return nil, err
	}
	if user == nil || !user.IsActive() || user.ID != uid {
		return nil, ErrStudioAccessDenied
	}
	key := &APIKey{
		ID: kid, UserID: uid, User: user, GroupID: &gid, Group: group, GroupIDs: []int64{gid},
		Name: "生图画布", Status: StatusActive, studioBilling: true,
	}
	if err := s.loadUserGroupDeniedModels(ctx, key); err != nil {
		return nil, err
	}
	return s.validateSiteKey(ctx, key)
}
