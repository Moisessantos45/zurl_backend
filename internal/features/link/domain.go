package link

import (
	"context"
	"fmt"
	"strings"
	"zurl/internal/models"
)

type Repository interface {
	WithTransaction(fn func(repo *SqliteRepository) error) error
	List(ctx context.Context, userID uint64, offset int, limit int) ([]models.Link, int64, error)
	GetByID(ctx context.Context, id uint64) (*models.Link, error)
	GetByShortURL(ctx context.Context, shortURL string) (*models.Link, error)
	Create(ctx context.Context, link *models.Link) error
	Update(ctx context.Context, id uint64, data map[string]any) error
}

type Service interface {
	List(ctx context.Context, authID uint64, page int, pageSize int) (*Paginated, error)
	GetByID(ctx context.Context, authID uint64, id uint64) (*models.Link, error)
	GetByShortURL(ctx context.Context, shortURL string) (*models.Link, error)
	Create(ctx context.Context, authID uint64, name string, longURL string) (*models.Link, error)
	Update(ctx context.Context, authID uint64, id uint64, name *string, longURL *string) error
}

type Paginated struct {
	Data     []models.Link     `json:"data"`
	Paginate models.Pagination `json:"paginate"`
}

func New(userID uint64, name string, longURL string, shortURL string) (*models.Link, error) {
	if userID == 0 {
		return nil, fmt.Errorf("userID cannot be zero")
	}

	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("name cannot be empty")
	}

	if strings.TrimSpace(shortURL) == "" {
		return nil, fmt.Errorf("shortURL cannot be empty")
	}

	if strings.TrimSpace(longURL) == "" {
		return nil, fmt.Errorf("longURL cannot be empty")
	}

	return &models.Link{
		UserID:   userID,
		Name:     name,
		ShortURL: shortURL,
		LongURL:  longURL,
	}, nil
}

func BuildUpdateData(name *string, longURL *string) map[string]any {
	data := make(map[string]any)

	if name != nil && strings.TrimSpace(*name) != "" {
		data["name"] = *name
	}

	if longURL != nil && strings.TrimSpace(*longURL) != "" {
		data["long_url"] = *longURL
	}

	return data
}
