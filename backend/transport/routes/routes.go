package routes

import (
	"github.com/gin-gonic/gin"
	controllers "github.com/honzie-y/horse-coin/backend/controllers"
	"github.com/honzie-y/horse-coin/backend/middleware"
	"gorm.io/gorm"
)


func SetupRoutes(router *gin.Engine, db *gorm.DB) {

	router.POST("/register", controllers.RegisterUser(db))
	router.POST("/login", controllers.LoginUser(db))
	router.POST("/logout", middleware.AuthMiddleware(), controllers.LogoutUser(db))
	router.POST("/refresh", controllers.RefreshTokenHandler(db))
}