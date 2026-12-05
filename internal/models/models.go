package models

import (
	"time"
)

type Auth struct {
	ID               uint64 `json:"id" gorm:"primaryKey"`
	Email            string `json:"email" gorm:"unique;not null"`
	PasswordHash     string `json:"-" gorm:"not null"`
	TwoFactorSecret  string `json:"-" gorm:"size:26"`
	TwoFactorEnabled bool   `json:"two_factor_enabled" gorm:"default:false"`
	FirstSession     bool   `json:"first_session" gorm:"default:true"`
	FullProfile      bool   `json:"full_profile" gorm:"default:false"`
	EmailConfirmed   bool   `json:"email_confirmed" gorm:"default:false"`
	Active           bool   `json:"active" gorm:"default:true"`
	Token            string `json:"token" gorm:"type:text"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type User struct {
	ID        uint64 `json:"id" gorm:"primaryKey"`
	AuthID    uint64 `json:"auth_id" gorm:"uniqueIndex;not null"`
	FirstName string `json:"first_name" gorm:"not null;size:100"`
	LastName  string `json:"last_name" gorm:"not null;size:100"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Auth Auth `json:"-" gorm:"foreignKey:AuthID"`
}

type Link struct {
	ID        uint64    `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"not null;size:100"`
	ShortURL  string    `json:"short_url" gorm:"unique;not null"`
	LongURL   string    `json:"long_url" gorm:"not null"`
	UserID    uint64    `json:"user_id" gorm:"not null;index:idx_links_user_created,priority:1"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime;index:idx_links_user_created,priority:2,sort:desc"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	User User `json:"-" gorm:"foreignKey:UserID"`
}

var Models = []any{
	&Auth{},
	&User{},
	&Link{},
}
