package repository

import (
	"context"

	"gorm.io/gorm"

	"yunshanghua/internal/model"
)

type TeamWithStats struct {
	model.Team
	MemberCount int64 `json:"member_count"`
}

type TeamRepository interface {
	Create(ctx context.Context, team *model.Team) error
	Update(ctx context.Context, team *model.Team) error
	FindByID(ctx context.Context, id uint64) (*model.Team, error)
	FindByName(ctx context.Context, name string) (*model.Team, error)
	ListWithStats(ctx context.Context) ([]TeamWithStats, error)
}

type teamRepo struct {
	db *gorm.DB
}

func NewTeamRepository(db *gorm.DB) TeamRepository {
	return &teamRepo{db: db}
}

func (r *teamRepo) Create(ctx context.Context, team *model.Team) error {
	return r.db.WithContext(ctx).Create(team).Error
}

func (r *teamRepo) Update(ctx context.Context, team *model.Team) error {
	return r.db.WithContext(ctx).Save(team).Error
}

func (r *teamRepo) FindByID(ctx context.Context, id uint64) (*model.Team, error) {
	var team model.Team
	if err := r.db.WithContext(ctx).First(&team, id).Error; err != nil {
		return nil, err
	}
	return &team, nil
}

func (r *teamRepo) FindByName(ctx context.Context, name string) (*model.Team, error) {
	var team model.Team
	if err := r.db.WithContext(ctx).Where("name = ?", name).First(&team).Error; err != nil {
		return nil, err
	}
	return &team, nil
}

func (r *teamRepo) ListWithStats(ctx context.Context) ([]TeamWithStats, error) {
	var result []TeamWithStats
	err := r.db.WithContext(ctx).
		Table("teams").
		Select("teams.*, COUNT(users.id) AS member_count").
		Joins("LEFT JOIN users ON users.team_id = teams.id").
		Group("teams.id").
		Order("teams.id DESC").
		Scan(&result).Error
	return result, err
}
