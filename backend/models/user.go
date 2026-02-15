package models

import "time"

// TODO: Add validation tags for password

type User struct {
	ID uint `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID string `json:"user_id" gorm:"uniqueIndex;not null"`
	Email string `json:"email" gorm:"unique;not null" validate:"required,email"`
	Username string `json:"username" gorm:"unique;not null" validate:"required,min=1,max=20"`
	Password string `json:"-" gorm:"not null" validate:"required,min=8,password"`
	Role string `json:"role" gorm:"default:USER" validate:"oneof=ADMIN USER"`
	GameCoins int `json:"game_coins" gorm:"not null"`
	Token string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type UserLogin struct {
	Email string `json:"email" validate:"required,email" binding:"required"`
	Password string `json:"password" validate:"required,min=8,password" binding:"required"`
}

type UserResponse struct {
	UserID string `json:"user_id"`
	Email string `json:"email"`
	Username string `json:"username"`
	Role string `json:"role"`
	GameCoins int `json:"game_coins"`
}

type Player struct {
	ID int
	UserID string
}