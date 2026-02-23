package utils

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/models"
	"gorm.io/gorm"
)

type SignedDetails struct {
	Email string `json:"email"`
	Username string `json:"username"`
	UserID uuid.UUID `json:"user_id"`
	Role string `json:"role"`
	jwt.RegisteredClaims
}

var SECRET_KEY string = os.Getenv("SECRET_KEY")
var SECRET_REFRESH_KEY string = os.Getenv("SECRET_REFRESH_KEY")

func GenerateAllTokens(email, username, role string, userID uuid.UUID) (string, string, error) {
	claims := &SignedDetails{
		Email: email,
		Username: username,
		UserID: userID,
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: "DrivingHorses",
			IssuedAt: jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(SECRET_KEY))

	if err != nil {
		return "", "", err
	}

	refreshClaims := &SignedDetails{
		Email: email,
		Username: username,
		UserID: userID,
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: "DrivingHorses",
			IssuedAt: jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * 7 * time.Hour)),
		},
	}
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	signedRefreshToken, err := refreshToken.SignedString([]byte(SECRET_REFRESH_KEY))

	if err != nil {
		return "", "", err
	}

	return signedToken, signedRefreshToken, nil
}

func UpdateAllTokens(signedToken, signedRefreshToken string, userID uuid.UUID, db *gorm.DB) error {
	var ctx, cancel = context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	result := db.WithContext(ctx).Model(&models.User{}).Where("user_id = ?", userID).Updates(map[string]interface{}{
		"token": signedToken,
		"refresh_token": signedRefreshToken,
	})

	if result.Error != nil {
		return result.Error
	}

	return nil
}

func ClearAllTokens(userID uuid.UUID, db *gorm.DB) error {
	var ctx, cancel = context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	result := db.WithContext(ctx).Model(&models.User{}).Where("user_id = ?", userID).Updates(map[string]interface{}{
		"token": nil,
		"refresh_token": nil,
	})

	if result.Error != nil {
		return result.Error
	}

	return nil
}


func ValidateToken(tokeString string) (*SignedDetails, error) {
	claims := &SignedDetails{}

	token, err := jwt.ParseWithClaims(tokeString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(SECRET_KEY), nil
	})

	if err != nil || !token.Valid {
		return nil, err
	}

	if claims.ExpiresAt.Time.Before(time.Now()) {
		return nil, errors.New("token has expired")
	}

	return claims, nil
}

func ValidateRefreshToken(tokenString string) (*SignedDetails, error) {
	claims := &SignedDetails{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(SECRET_REFRESH_KEY), nil
	})

	if err != nil || !token.Valid {
		return nil, err
	}

	if claims.ExpiresAt.Time.Before(time.Now()) {
		return nil, errors.New("refresh token has expired")
	}

	return claims, nil
}


func GetAccessToken(c *gin.Context) (string, error) {
	tokenString, err := c.Cookie("access_token")
	if err != nil {
		return "", nil
	}

	return tokenString, nil
}