package models

import (
	"time"

	"github.com/google/uuid"
)

// TODO: Add validation tags for password

type User struct {
	UserID uuid.UUID `json:"user_id" gorm:"primaryKey;column:user_id;type:uuid;not null;index;unique;default:gen_random_uuid()"`
	Email string `json:"email" gorm:"column:email;unique;not null" validate:"required,email"`
	Username string `json:"username" gorm:"column:username;not null" validate:"required,min=2,max=20"`
	Password string `json:"password" gorm:"column:password;not null" validate:"required,min=8,password"`
	Role string `json:"role" gorm:"column:role;default:USER" validate:"oneof=ADMIN USER"`
	GameCoins int `json:"game_coins" gorm:"column:game_coins;not null"`
	Token *string `json:"token" gorm:"column:token"`
	RefreshToken *string `json:"refresh_token" gorm:"column:refresh_token"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

type UserLogin struct {
	Email string `json:"email" validate:"required,email" binding:"required"`
	Password string `json:"password" validate:"required,min=8,password" binding:"required"`
}

type UserResponse struct {
	UserID uuid.UUID `json:"user_id"`
	Email string `json:"email"`
	Username string `json:"username"`
	Role string `json:"role"`
	GameCoins int `json:"game_coins"`
}