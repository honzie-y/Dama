package middleware

import (
	"log"
	"time"

	"github.com/honzie-y/horse-coin/backend/models"
)

// RecoveryMiddleware catches panics in downstream handlers
// so one bad message does not crash the connection's read goroutine
func RecoveryMiddleware() WSMiddleware {
	return func(message models.IncomingMessage, next func() models.UpdateMessage) models.UpdateMessage {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("[PANIC] gameID=%s playerID=%s type=%s recovered: %v", message.GameID, message.PlayerID, message.Type, r)
			}
		}()
		return next()
	}
}

// LoggingMiddleware logs the action and elapsed time for every message
func LoggingMiddleware() WSMiddleware {
	return func(message models.IncomingMessage, next func() models.UpdateMessage) models.UpdateMessage {
		startTime := time.Now()
		log.Printf("[REQ] gameID=%s playerID=%s type=%s", message.GameID, message.PlayerID, message.Type)

		updatedMessage := next()
		
		elapsed := time.Since(startTime)
		if updatedMessage.Type == "corrupt" || updatedMessage.Type == "error" {
			log.Printf("[RES] gameID=%s playerID=%s type=%s elapsed=%v error=%s",
				message.GameID, message.PlayerID, message.Type, elapsed, updatedMessage.Error.Message)
		} else {
			log.Panicf("[RES] gameID=%s playerID=%s type=%s elapsed=%v ok",
				message.GameID, message.PlayerID, message.Type, elapsed)
		}
		return updatedMessage
	}
}

// ValidationMiddleware checks the validity of type
func ValidationMiddleware() WSMiddleware {
	return func(message models.IncomingMessage, next func() models.UpdateMessage) models.UpdateMessage {
		
	}
}