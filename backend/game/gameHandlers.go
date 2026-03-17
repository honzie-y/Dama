package game

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/models"
	"github.com/redis/go-redis/v9"
)

/* ----- Roll Dice ----- */ 
type RollDiceHandler struct {}

func (h *RollDiceHandler) Handle(message *models.IncomingMessage, redis *redis.Client) (*models.GenericUpdateMessage, error) {
	var rolledDices Dices
	err := json.Unmarshal(message.Payload, &rolledDices)
	
	if err != nil {
		return sendError(1007, "Invalid Payload Data"), err
	}

	dicesInfo, ok := DicesInfoMap[rolledDices]
	if !ok {
		return sendError(1011, "Internal Error"), errors.New("Dices not found in map")
	}

	switch dicesInfo.Type {
	case "赏采":
	case "罚采":
	case "散采":
	default:
		return sendError(1011, "Internal Error"), errors.New("Unknown internal error")
	}


	return nil, nil
}

func handleShangCai(gameID uuid.UUID, playerID uuid.UUID, dices Dices, N int, redis *redis.Client) (*shangCaiPayload, error) {
	var ctx, cancel = context.WithTimeout(context.Background(), time.Second*60)
	defer cancel()
	horsesPiecesString, err := redis.HGet(ctx, playerKey(gameID, playerID), "horse_pieces").Result()

	if err != nil {
		return nil, err
	}

	var horsePieces []models.HorseState
	err = json.Unmarshal([]byte(horsesPiecesString), &horsePieces)
	
	if err != nil {
		return nil, err
	}

	
	

	

	return nil, nil
}

/* ----- End of Roll Dice ----- */




/* ----- Walk Horses ----- */
type WalkHorsesHandler struct {}

func (h *WalkHorsesHandler) Handle(message *models.IncomingMessage, redis *redis.Client) (*models.GenericUpdateMessage, error) {
	return nil, nil
}

func calculateWalkOptions() {}

func updateStateAfterWalk() {}
/* ----- End of Walk Horses ----- */



// handler for error message generation
func sendError(code int, message string) (*models.GenericUpdateMessage) {
	payload := models.ErrorMessage{
		Code: code,
		Message: message,
	}
	payloadJSON, _ := json.Marshal(payload)
	return &models.GenericUpdateMessage{Type: "ERROR", Payload: payloadJSON}
}


func gameKey(gameID uuid.UUID) string {
	return fmt.Sprintf("game:%s", gameID)
}

func playerKey(gameID, playerID uuid.UUID) string {
	return fmt.Sprintf("game:%s:player:%s", gameID, playerID)
}