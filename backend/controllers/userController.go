package controllers

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/honzie-y/horse-coin/backend/models"
	"golang.org/x/crypto/argon2"
	"gorm.io/gorm"
	"github.com/google/uuid"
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

		user.UserID = uuid.New().String()
		user.Password = hashedPassword
		user.GameCoins = startGameCoins

		insertResult := db.WithContext(ctx).Create(&user)

		if insertResult.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return 
		}

		c.JSON(http.StatusCreated, gin.H{
			"user": models.UserResponse{
				UserID: user.UserID,
				Email: user.Email,
				Username: user.Username,
				Role: user.Role,
				GameCoins: user.GameCoins,
			},
		})
	}
}