package link

import (
	"context"
	"zurl/internal/models"
	"zurl/internal/shared/helper"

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
func (r *SqliteRepository) List(ctx context.Context, userId uint64, offset int, limit int) ([]models.Link, int64, error) {
	var links []models.Link
	var total int64
	base := r.db.WithContext(ctx).
		Model(&models.Link{}).
		Where("user_id = ?", userId)

	countQuery := base.Session(&gorm.Session{})
	dataQuery := base.Session(&gorm.Session{})

	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	err := dataQuery.
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&links).Error

	if err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return links, total, nil
}

func (r *SqliteRepository) GetByID(ctx context.Context, id uint64) (*models.Link, error) {
	var link models.Link
	if err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&link).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	return &link, nil
}

func (r *SqliteRepository) GetByShortURL(ctx context.Context, shortURL string) (*models.Link, error) {
	var link models.Link
	if err := r.db.WithContext(ctx).
		Select("id", "short_url", "long_url").
		Where("short_url = ?", shortURL).
		First(&link).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	return &link, nil
}
func (r *SqliteRepository) Create(ctx context.Context, link *models.Link) error {
	if err := r.db.WithContext(ctx).Create(link).Error; err != nil {
		return helper.TranslateDBError(err)
	}

	return nil
}

func (r *SqliteRepository) Update(ctx context.Context, id uint64, data map[string]any) error {
	if err := r.db.WithContext(ctx).
		Model(&models.Link{}).
		Where("id = ?", id).
		Updates(data).Error; err != nil {
		return helper.TranslateDBError(err)
	}

	return nil
}
