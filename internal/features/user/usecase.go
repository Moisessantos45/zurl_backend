package user

import (
	"context"
	"fmt"
	"log"
	"zurl/internal/features/auth"
	"zurl/internal/models"
)

type UseCase struct {
	repo   Repository
	ucAuth auth.Service
}

func NewUseCase(repo Repository, ucAuth auth.Service) Service {
	return &UseCase{repo: repo, ucAuth: ucAuth}
}

func (uc *UseCase) GetIDByAuthID(ctx context.Context, authID uint64) (uint64, error) {
	if authID == 0 {
		return 0, nil
	}

	return uc.repo.GetIDByAuthID(ctx, authID)
}

func (uc *UseCase) GetByAuthID(ctx context.Context, authID uint64) (*UserDetail, error) {
	if authID == 0 {
		return nil, nil
	}

	user, err := uc.repo.GetByAuthID(ctx, authID)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, nil
	}

	return user, nil
}

func (uc *UseCase) GetEmailByID(ctx context.Context, id uint64) (string, error) {
	if id == 0 {
		return "", nil
	}

	return uc.repo.GetEmailByID(ctx, id)
}

func (uc *UseCase) Create(ctx context.Context, authID uint64, firstName, lastName string) (*models.User, error) {
	if authID == 0 {
		return nil, fmt.Errorf("invalid authID: %d", authID)
	}

	newUser, err := New(authID, firstName, lastName)
	if err != nil {
		log.Printf("Error creating user: %v", err)
		return nil, err
	}

	err = uc.repo.WithTransaction(func(repo *SqliteRepository) error {
		if err := repo.Create(ctx, newUser); err != nil {
			return err
		}

		if err := repo.ChangeCompletedProfile(ctx, newUser.AuthID, true); err != nil {
			return fmt.Errorf("error al actualizar el perfil completo en auth: %v", err)
		}

		return nil
	})
	log.Printf("User created successfully with ID: %d", newUser.ID)

	return newUser, err
}

func (uc *UseCase) Update(ctx context.Context, authID uint64, firstName *string, lastName *string) error {
	if authID == 0 {
		return nil
	}

	user, err := uc.repo.GetByAuthID(ctx, authID)
	if err != nil {
		return err
	}

	updateData := BuildUserUpdateData(firstName, lastName)

	return uc.repo.Update(ctx, user.ID, updateData)
}

func (uc *UseCase) UploadAvatar(ctx context.Context, authID uint64, fileId, path, mimeType string, size int64) error {
	return nil
}
