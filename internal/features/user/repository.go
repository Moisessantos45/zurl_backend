package user

import (
	"context"

	"zurl/internal/models"
	"zurl/internal/shared/errorsx"
	"zurl/internal/shared/helper"

	"errors"

	"gorm.io/gorm"
)

type SqliteRepository struct {
	db *gorm.DB
}

func NewSqliteRepository(db *gorm.DB) Repository {
	return &SqliteRepository{db: db}
}

func (r *SqliteRepository) WithTransaction(fn func(repo *SqliteRepository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		txRepo := &SqliteRepository{db: tx}
		return fn(txRepo)
	})
}

func (r *SqliteRepository) GetIDByAuthID(ctx context.Context, authID uint64) (uint64, error) {
	var userID uint64
	err := r.db.WithContext(ctx).
		Model(&models.User{}).
		Select("id").Where("auth_id = ?", authID).Scan(&userID).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return 0, nil
		}
		return 0, helper.TranslateDBError(err)
	}

	return userID, nil
}

func (r *SqliteRepository) GetByAuthID(ctx context.Context, authID uint64) (*UserDetail, error) {
	var user UserDetail

	err := r.db.WithContext(ctx).
		Model(&models.User{}).
		Select(`
			users.id,
			users.first_name,
			users.last_name,
			auths.email
		`).
		Joins("JOIN auths ON auths.id = users.auth_id").
		Where("users.auth_id = ?", authID).
		First(&user).Error

	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &user, nil
}

func (r *SqliteRepository) GetEmailByID(ctx context.Context, id uint64) (string, error) {
	var email string
	err := r.db.WithContext(ctx).
		Model(&models.User{}).
		Select("auths.email").
		Joins("JOIN auths ON auths.id = users.auth_id").
		Where("users.id = ?", id).
		Scan(&email).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return "", nil
		}
		return "", helper.TranslateDBError(err)
	}

	return email, nil
}

func (r *SqliteRepository) Create(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *SqliteRepository) Update(ctx context.Context, id uint64, data map[string]any) error {
	result := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", id).
		Updates(data)

	if result.Error != nil {
		return helper.TranslateDBError(result.Error)
	}

	if result.RowsAffected == 0 {
		return errorsx.ErrNotFound
	}

	return nil
}

func (r *SqliteRepository) UpdateAvatarURL(ctx context.Context, userID uint64, avatarID uint64) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", userID).
		Update("avatar_id", avatarID).Error)
}

func (r *SqliteRepository) ChangeCompletedProfile(ctx context.Context, userId uint64, complete bool) error {
	return r.db.WithContext(ctx).Model(&models.Auth{}).Where("id = ?", userId).Update("full_profile", complete).Error
}
