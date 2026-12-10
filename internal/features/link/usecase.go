package link

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"zurl/internal/features/user"
	"zurl/internal/models"
	"zurl/internal/shared/errorsx"
	"zurl/internal/shared/utils"

	"github.com/redis/go-redis/v9"
)

const shortURLCacheTTL = 5 * time.Minute

type UseCase struct {
	repo   Repository
	ucUser user.Service
	rd     *redis.Client
}

func NewUseCase(repo Repository, ucUser user.Service, rd *redis.Client) Service {
	return &UseCase{repo: repo, ucUser: ucUser, rd: rd}
}

func (uc *UseCase) List(ctx context.Context, authID uint64, page int, pageSize int) (*Paginated, error) {
	if authID == 0 {
		return nil, fmt.Errorf("authID cannot be zero")
	}

	userID, err := uc.ucUser.GetIDByAuthID(ctx, authID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user ID by authID: %w", err)
	}

	if userID == 0 {
		return nil, fmt.Errorf("user not found for authID: %d", authID)
	}

	if page <= 0 {
		page = 1
	}

	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	links, total, err := uc.repo.List(ctx, userID, offset, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to list links: %w", err)
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errors.New("page out of range")
	}

	for i := range links {
		links[i].ShortURL = utils.BuildEvidenceURL(links[i].ShortURL)
	}

	return &Paginated{
		Data: links,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) GetByID(ctx context.Context, authID uint64, id uint64) (*models.Link, error) {
	if authID == 0 {
		return nil, fmt.Errorf("authID cannot be zero")
	}

	if id == 0 {
		return nil, fmt.Errorf("id cannot be zero")
	}

	link, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get link by ID: %w", err)
	}

	if link == nil {
		return nil, fmt.Errorf("link does not belong to the authenticated user")
	}

	return link, nil
}

func (uc *UseCase) GetByShortURL(ctx context.Context, shortURL string) (*models.Link, error) {
	if strings.TrimSpace(shortURL) == "" {
		return nil, fmt.Errorf("shortURL cannot be empty")
	}

	cacheKey := "shorturl:" + shortURL
	if uc.rd != nil {
		cacheCtx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
		cachedLongURL, err := uc.rd.Get(cacheCtx, cacheKey).Result()
		cancel()
		if err == nil && cachedLongURL != "" {
			return &models.Link{
				ShortURL: shortURL,
				LongURL:  cachedLongURL,
			}, nil
		}
	}

	link, err := uc.repo.GetByShortURL(ctx, shortURL)
	if err != nil {
		return nil, fmt.Errorf("failed to get link by shortURL: %w", err)
	}

	if uc.rd != nil && link != nil && link.LongURL != "" {
		cacheCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 300*time.Millisecond)
		_ = uc.rd.Set(cacheCtx, cacheKey, link.LongURL, shortURLCacheTTL).Err()
		cancel()
	}

	return link, nil
}

func (uc *UseCase) Create(ctx context.Context, authID uint64, name string, longURL string) (*models.Link, error) {
	if authID == 0 {
		return nil, fmt.Errorf("authID cannot be zero")
	}

	userID, err := uc.ucUser.GetIDByAuthID(ctx, authID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user ID by authID: %w", err)
	}

	if userID == 0 {
		return nil, fmt.Errorf("user not found for authID: %d", authID)
	}

	const maxAttempts = 5

	for range maxAttempts {
		shortURL, err := utils.GenerateRandomSlug(6)
		if err != nil {
			return nil, fmt.Errorf("failed to generate short URL: %w", err)
		}

		data, err := New(userID, name, longURL, shortURL)
		if err != nil {
			return nil, fmt.Errorf("failed to create new link data: %w", err)
		}

		err = uc.repo.Create(ctx, data)
		if err == nil {
			return data, nil
		}

		if errors.Is(err, errorsx.ErrAlreadyExists) {
			continue
		}

		return nil, fmt.Errorf("failed to create link: %w", err)
	}

	return nil, fmt.Errorf("failed to generate unique short URL after %d attempts", maxAttempts)
}

func (uc *UseCase) Update(ctx context.Context, authID uint64, id uint64, name *string, longURL *string) error {
	if authID == 0 {
		return fmt.Errorf("authID cannot be zero")
	}

	if id == 0 {
		return fmt.Errorf("id cannot be zero")
	}

	userID, err := uc.ucUser.GetIDByAuthID(ctx, authID)
	if err != nil {
		return fmt.Errorf("failed to get user ID by authID: %w", err)
	}

	if userID == 0 {
		return fmt.Errorf("user not found for authID: %d", authID)
	}

	var existingShortURL string
	if longURL != nil && uc.rd != nil {
		if existing, getErr := uc.repo.GetByID(ctx, id); getErr == nil && existing != nil {
			existingShortURL = existing.ShortURL
		}
	}

	data := BuildUpdateData(name, longURL)

	err = uc.repo.Update(ctx, id, data)
	if err != nil {
		return fmt.Errorf("failed to update link: %w", err)
	}

	if existingShortURL != "" && uc.rd != nil {
		cacheCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 300*time.Millisecond)
		_ = uc.rd.Del(cacheCtx, "shorturl:"+existingShortURL).Err()
		cancel()
	}

	return nil
}
