package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	ws "github.com/honzie-y/horse-coin/backend/transport/websocket"
)

func UserJoinGame() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := GetUserIDFromContext(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		ws.ServeUserWs(c, userID)
	}
}

func GuestJoinGame() gin.HandlerFunc {
	return func(c *gin.Context) {
		ws.ServeGuestWs(c)
	}
}