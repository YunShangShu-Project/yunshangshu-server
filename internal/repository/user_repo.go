package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"yunshanghua/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	Update(ctx context.Context, user *model.User) error
	FindByID(ctx context.Context, id uint64) (*model.User, error)
	FindByIDWithTeam(ctx context.Context, id uint64) (*model.User, error)
	FindByTeamAndPhone(ctx context.Context, teamID uint64, phone string) (*model.User, error)
	FindByIDAndTeam(ctx context.Context, userID, teamID uint64) (*model.User, error)
	ListActiveByTeam(ctx context.Context, teamID uint64) ([]model.User, error)
	ListAll(ctx context.Context, teamID *uint64) ([]model.User, error)
	UpdateLoginInfo(ctx context.Context, userID uint64, openID *string, loginAt time.Time) error
	UpdateWxOpenID(ctx context.Context, userID uint64, openID string) error
	IncrementSubscribeQuota(ctx context.Context, userID uint64, delta int) (int, error)
	ResetSubscribeQuota(ctx context.Context, userID uint64) error
	UpdateStatus(ctx context.Context, userID uint64, status int16) error
}

type userRepo struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepo{db: db}
}

func (r *userRepo) Create(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *userRepo) Update(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

func (r *userRepo) FindByID(ctx context.Context, id uint64) (*model.User, error) {
	var user model.User
	if err := r.db.WithContext(ctx).First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepo) FindByIDWithTeam(ctx context.Context, id uint64) (*model.User, error) {
	var user model.User
	if err := r.db.WithContext(ctx).Preload("Team").First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepo) FindByTeamAndPhone(ctx context.Context, teamID uint64, phone string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).
		Preload("Team").
		Where("team_id = ? AND phone = ?", teamID, phone).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepo) FindByIDAndTeam(ctx context.Context, userID, teamID uint64) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).
		Where("id = ? AND team_id = ?", userID, teamID).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepo) ListActiveByTeam(ctx context.Context, teamID uint64) ([]model.User, error) {
	var users []model.User
	err := r.db.WithContext(ctx).
		Where("team_id = ? AND status = ?", teamID, model.UserStatusActive).
		Order("id ASC").
		Find(&users).Error
	return users, err
}

func (r *userRepo) ListAll(ctx context.Context, teamID *uint64) ([]model.User, error) {
	var users []model.User
	q := r.db.WithContext(ctx).Preload("Team").Order("id DESC")
	if teamID != nil && *teamID > 0 {
		q = q.Where("team_id = ?", *teamID)
	}
	err := q.Find(&users).Error
	return users, err
}

func (r *userRepo) UpdateLoginInfo(ctx context.Context, userID uint64, openID *string, loginAt time.Time) error {
	updates := map[string]any{
		"last_login_at": loginAt,
		"updated_at":    loginAt,
	}
	if openID != nil && *openID != "" {
		updates["wx_openid"] = *openID
	}
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", userID).Updates(updates).Error
}

func (r *userRepo) UpdateWxOpenID(ctx context.Context, userID uint64, openID string) error {
	return r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("id = ?", userID).
		Updates(map[string]any{
			"wx_openid":  openID,
			"updated_at": time.Now(),
		}).Error
}

func (r *userRepo) IncrementSubscribeQuota(ctx context.Context, userID uint64, delta int) (int, error) {
	var quota int
	err := r.db.WithContext(ctx).Raw(
		`UPDATE users
		 SET subscribe_quota = GREATEST(subscribe_quota + ?, 0),
		     updated_at = ?
		 WHERE id = ?
		 RETURNING subscribe_quota`,
		delta, time.Now(), userID,
	).Scan(&quota).Error
	return quota, err
}

func (r *userRepo) ResetSubscribeQuota(ctx context.Context, userID uint64) error {
	return r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("id = ?", userID).
		Updates(map[string]any{
			"subscribe_quota": 0,
			"updated_at":      time.Now(),
		}).Error
}

func (r *userRepo) UpdateStatus(ctx context.Context, userID uint64, status int16) error {
	return r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("id = ?", userID).
		Updates(map[string]any{"status": status, "updated_at": time.Now()}).Error
}
