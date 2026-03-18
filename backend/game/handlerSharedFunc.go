package game

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/models"
)

// handler for error message generation
func sendError(gameID uuid.UUID, code int, message string) (models.GenericUpdateMessage) {
	payload := models.ErrorMessage{
		Code: code,
		Message: message,
	}
	payloadJSON, _ := json.Marshal(payload)
	return models.GenericUpdateMessage{GameID: gameID, Type: "ERROR", Payload: payloadJSON}
}


func gameKey(gameID uuid.UUID) string {
	return fmt.Sprintf("game:%s", gameID)
}

func playerKey(gameID, playerID uuid.UUID) string {
	return fmt.Sprintf("game:%s:player:%s", gameID, playerID)
}