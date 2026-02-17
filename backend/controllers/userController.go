package controllers

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/models"
	"github.com/honzie-y/horse-coin/backend/utils"
	"golang.org/x/crypto/argon2"
	"gorm.io/gorm"
)

const (
	memory = 64 * 1024
	iterations = 3
	parallelism = 2
	saltLength = 16
	keyLength = 32
)

const startGameCoins = 1000

func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, keyLength)

	return fmt.Sprintf("%s$%s",
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

func VerifyPassword(password, encoded string) bool {

	parts := strings.Split(encoded, "$")
	if len(parts) != 2 {
		return false
	}

	salt, _ := base64.RawStdEncoding.DecodeString(parts[0])
	storedHash, _ := base64.RawStdEncoding.DecodeString(parts[1])

	computedHash := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, keyLength)

	return subtle.ConstantTimeCompare(storedHash, computedHash) == 1
}

func RegisterUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var user models.User

		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data"})
			return
		}

		validate := getValidator()

		if err := validate.Struct(user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed", "details": err.Error()})
			log.Printf("Validation error: %v, username: %s, email: %s", err.Error(), user.Username, user.Email)
			return
		}

		hashedPassword, err := HashPassword(user.Password)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
			return
		}

		var ctx, cancel = context.WithTimeout(c, time.Second*100)
		defer cancel()

		var count int64

		result := db.WithContext(ctx).Model(&models.User{}).Where("email = ?", user.Email).Count(&count)

		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check existing user"})
			return
		}
		if count > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
			return
		}

		user.Password = hashedPassword
		user.GameCoins = startGameCoins

		createResult := db.WithContext(ctx).Create(&user)

		if createResult.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully"})
	}
}

func LoginUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var userLogin models.UserLogin

		if err := c.ShouldBindJSON(&userLogin); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data"})
			return
		}

		var ctx, cancel = context.WithTimeout(c, 100*time.Second)
		defer cancel()

		var foundUser models.User

		result := db.WithContext(ctx).Where("email = ?", userLogin.Email).Take(&foundUser)

		if result.Error != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
			return
		}

		if !VerifyPassword(userLogin.Password, foundUser.Password) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
			return
		}

		token, refreshToken, err := utils.GenerateAllTokens(foundUser.Email, foundUser.Username,foundUser.Role, foundUser.UserID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate tokens"})
			return
		}

		err = utils.UpdateAllTokens(token, refreshToken, foundUser.UserID, db)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update tokens"})
		}

		http.SetCookie(c.Writer, &http.Cookie{
			Name: "access_token",
			Value: token,
			Path: "/",
			MaxAge: 86400,
			Secure: true,
			HttpOnly: true,
			SameSite: http.SameSiteNoneMode,
		})

		http.SetCookie(c.Writer, &http.Cookie{
			Name: "refresh_token",
			Value: refreshToken,
			Path: "/",
			MaxAge: 604800,
			Secure: true,
			HttpOnly: true,
			SameSite: http.SameSiteNoneMode,
		})

		c.JSON(http.StatusOK, models.UserResponse{
			UserID: foundUser.UserID,
			Email: foundUser.Email,
			Username: foundUser.Username,
			Role: foundUser.Role,
			GameCoins: foundUser.GameCoins,
		})
	}
}

func LogoutUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := GetUserIDFromContext(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		fmt.Println("User ID from Logout request:", userID)

		err = utils.UpdateAllTokens("", "", userID, db)
		
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error logging out"})
			return
		}

		http.SetCookie(c.Writer, &http.Cookie{
			Name: "access_token",
			Value: "",
			Path: "/",
			MaxAge: -1,
			Secure: true,
			HttpOnly: true,
			SameSite: http.SameSiteNoneMode,
		})

		http.SetCookie(c.Writer, &http.Cookie{
			Name: "refresh_token",
			Value: "",
			Path: "/",
			MaxAge: -1,
			Secure: true,
			HttpOnly: true,
			SameSite: http.SameSiteNoneMode,
		})

		c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
	}
}

func RefreshTokenHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var ctx, cancel = context.WithTimeout(c, 100*time.Second)
		defer cancel()

		refreshToken, err := c.Cookie("refresh_token")
		
		if err != nil {
			fmt.Println("error", err.Error())
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unable to retrieve refresh token from cookie"})
		}

		claim, err := utils.ValidateRefreshToken(refreshToken)
		if err != nil || claim == nil {
			fmt.Println("error", err.Error())
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired refresh token"})
			return
		}

		var foundUser models.User

		result := db.WithContext(ctx).Where("user_id = ?", claim.UserID).Take(&foundUser)

		if result.Error != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
			return
		}

		newToken, newRefreshToken, _ := utils.GenerateAllTokens(foundUser.Email, foundUser.Username, foundUser.Role, foundUser.UserID)
		err = utils.UpdateAllTokens(newToken, newRefreshToken, foundUser.UserID, db)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating tokens"})
			return
		}

		// Change the domain when deploying to production
		c.SetCookie("access_token", newToken, 86400, "/", "localhost", true, true)
		c.SetCookie("refresh_token", newRefreshToken, 604800, "/", "localhost", true, true)

		c.JSON(http.StatusOK, gin.H{"message": "Tokens refreshed"})
	}
}

func GetUserIDFromContext(c *gin.Context) (uuid.UUID, error) {
	userIDRaw, exists := c.Get("userID")

	if !exists {
		return uuid.Nil, errors.New("User not found in context")
	}

	userID, ok := userIDRaw.(uuid.UUID)

	if !ok {
		return uuid.Nil, errors.New("Invalid user ID type")
	}

	return userID, nil
}