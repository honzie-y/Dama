package game

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/models"
	"github.com/redis/go-redis/v9"
)

var (
	nests = map[int]struct{}{
		9: {}, 18: {}, 27: {}, 36: {}, 45: {}, 54: {}, 63: {}, 72: {}}
)

// handler for error message generation
func sendError(gameID uuid.UUID, code int, message string) (models.UpdateMessage) {
	if code == 1011 {
		return models.UpdateMessage{
			GameID: gameID, Type: "corrupt", 
			Error: &models.ErrorInfo{
				Code: code,
				Message: message,
			}}
	}
	return models.UpdateMessage{
		GameID: gameID, 
		Type: "error",
		Error: &models.ErrorInfo{
			Code: code,
			Message: message,
		},
	}
}

func getGameState(ctx context.Context, gameID uuid.UUID, store *redis.Client) (models.GameState, error) {
	var match models.GameState
	matchString, err := store.Get(ctx, gameKey(gameID)).Result()
	if err == redis.Nil || err != nil {
		return models.GameState{}, err
	}
	err = json.Unmarshal([]byte(matchString), &match)
	if err != nil {
		return models.GameState{}, err
	}
	return match, nil
}

func saveGameState(ctx context.Context, gameID uuid.UUID, match models.GameState, store *redis.Client) (error) {
	matchJSON, err := json.Marshal(match)
	if err != nil {
		return err
	}
	return store.Set(ctx, gameKey(gameID), matchJSON, 0).Err()
}

func gameKey(gameID uuid.UUID) string {
	return fmt.Sprintf("game:%s", gameID)
}

func getPlayerIndex(playerID uuid.UUID, match *models.GameState) (int, error) {
	for i, p := range match.Players {
		if playerID == p.PlayerID {
			return i, nil
		}
	}

	return -1, fmt.Errorf("Player %s does not exist", playerID)
}

func checkAllHorsesOnBoard(horsePieces [20]models.HorseState) bool {
	horsesAllOnBoard := true
	for _, hp := range horsePieces {
		if hp.OnBoard == false {
			horsesAllOnBoard = false
			break
		}
	}
	return horsesAllOnBoard
}