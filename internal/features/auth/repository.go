package auth

import (
	"errors"
	"fmt"
	"log"
	"os"
	"zurl/internal/models"
	"zurl/internal/shared/errorsx"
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

func (r *SqliteRepository) Register(user *models.Auth) error {
	return r.db.Create(user).Error
}

func (r *SqliteRepository) GetByEmail(email string) (*models.Auth, error) {
	var user models.Auth
	err := r.db.Where("email = ? AND email_confirmed = ? AND active = ?", email, true, true).First(&user).Error

	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &user, nil
}

func (r *SqliteRepository) GetByEmailAny(email string) (*models.Auth, error) {
	var user models.Auth
	err := r.db.Where("email = ?", email).First(&user).Error

	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &user, nil
}

func (r *SqliteRepository) GetBasicByID(id uint64) (*UserBasic, error) {
	var user UserBasic
	err := r.db.Model(&models.Auth{}).Where("id = ? AND email_confirmed = ? AND active = ?", id, true, true).Take(&user).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &user, err
}

func (r *SqliteRepository) GetBasicByEmail(email string) (*UserBasic, error) {
	var user UserBasic
	err := r.db.Model(&models.Auth{}).Where("email = ? AND email_confirmed = ? AND active = ?", email, true, true).Take(&user).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &user, err
}

func (r *SqliteRepository) ExistsByEmail(email string) (bool, error) {
	var count int64
	err := r.db.Model(&models.Auth{}).Where("email = ?", email).Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *SqliteRepository) GetActiveUserByEmail(email string) (*models.Auth, error) {
	var user models.Auth
	err := r.db.
		Where("email = ?", email).First(&user).Error

	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	if user.Active == false {
		log.Printf("Intento de inicio de sesión con cuenta inactiva: %s", email)
		return nil, errorsx.ErrCodeAccountInactive
	}

	if user.EmailConfirmed == false {
		log.Printf("Intento de inicio de sesión con email no verificado: %s", email)
		return nil, errorsx.ErrCodeEmailNotVerified
	}

	return &user, nil
}

func (r *SqliteRepository) GetByID(userId uint64) (*models.Auth, error) {
	var user models.Auth
	err := r.db.Where("id = ? AND active = ? AND email_confirmed = ?", userId, true, true).First(&user).Error
	if err != nil {
		if errors.Is(helper.TranslateDBError(err), errorsx.ErrNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &user, nil
}

func (r *SqliteRepository) UpdateEmailConfirm(userId uint64) error {
	return r.db.Model(&models.Auth{}).Where("id = ?", userId).Update("email_confirmed", true).Error
}

func (r *SqliteRepository) UpdatePassword(userId uint64, newPassword string) error {
	return r.db.Model(&models.Auth{}).Where("id = ?", userId).Update("password_hash", newPassword).Error
}

func (r *SqliteRepository) SetTwoFactor(userId uint64, enabled bool, secret string) error {
	updates := map[string]any{
		"two_factor_enabled": enabled,
		"two_factor_secret":  "",
	}

	if enabled {
		updates["two_factor_secret"] = secret
	}

	return r.db.Model(&models.Auth{}).
		Where("id = ?", userId).
		Updates(updates).Error
}

func (r *SqliteRepository) ChangeStatus(id uint64, active bool) error {
	return r.db.Model(&models.Auth{}).Where("id = ?", id).Update("active", active).Error
}

func (r *SqliteRepository) DeleteByID(id uint64) error {
	return r.db.Where("id = ?", id).Delete(&models.Auth{}).Error
}

func (r *SqliteRepository) DeleteDefaultUser() error {
	defaultEmail := os.Getenv("DEFAULT_USER_EMAIL")
	if defaultEmail == "" {
		return nil
	}

	var auth models.Auth
	if err := r.db.Where("email = ?", defaultEmail).First(&auth).Error; err != nil {
		return err
	}

	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("auth_id = ?", auth.ID).Delete(&models.User{}).Error; err != nil {
			return err
		}
		if err := tx.Where("id = ?", auth.ID).Delete(&models.Auth{}).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *SqliteRepository) UpdateEmail(id uint64, email string) error {
	result := r.db.Model(&models.Auth{}).Where("id = ?", id).Updates(map[string]any{
		"email":           email,
		"email_confirmed": false,
	})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no auth found with id %d", id)
	}

	return nil
}
