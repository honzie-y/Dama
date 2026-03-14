package ws

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/models"
)

var levelCoinsMap = map[string]int{
	"easy": 100,
	"medium": 200,
	"hard": 300,
}

func groupBySize(players []JoinPlayer) map[int][]JoinPlayer {
	result := make(map[int][]JoinPlayer)
	for _, p := range players {
		result[p.GameSize] = append(result[p.GameSize], p)
	}
	return result
}

func findMatches(players []JoinPlayer, level string, size int) []models.GameState {
	var matchesNum int = len(players) / size
	if matchesNum == 0 {
		return nil
	}
	matches := make([]models.GameState, 0, matchesNum)
	for i := 0; i < matchesNum; i++ {
		playersInMatch := make([]models.PlayerState, 0, size)
		for j := 0; j < size; j++ {
			player := players[i * size + j]
			playersInMatch = append(playersInMatch, models.PlayerState{
				PlayerID: player.PlayerID,
				Username: player.Username,
				HorsePieces: [20]models.HorseState{},
				Points: 0,
				CurrDice: [3]int{},
				TrueDice: [3]int{},
				SideDice: make([][3]int, 0),
				TrueDicePunish: 0,
				Connected: false,
			})
		}
		matches = append(matches, models.GameState{
			GameID: uuid.New(),
			GameLevel: level,
			GameSize: size,
			Bot: false,
			Players: playersInMatch,
			CurrTurn: playersInMatch[0].PlayerID,
			TotalCoins: size * levelCoinsMap[level],
			Status: "ready",
			Round: 0,
			UpdatedAt: time.Now(),
		})
	}
	return matches
}

func (gm *GameManager) saveNewMatch(ctx context.Context, match models.GameState) error {
	pipe := gm.store.Pipeline()
	
	playerIDs := make([]string, len(match.Players))
	for i, p := range match.Players {
		playerIDs[i] = p.PlayerID.String()
	}

	playerIDsJSON, _ := json.Marshal(playerIDs)
	pipe.HSet(ctx, gameKey(match.GameID), map[string]interface{}{
		"game_id": match.GameID.String(),
		"player_ids": string(playerIDsJSON),
		"game_level": match.GameLevel,
		"game_size": match.GameSize,
		"bot": match.Bot,
		"curr_turn": match.CurrTurn.String(),
		"total_coins": match.TotalCoins,
		"status": match.Status,
		"round": match.Round,
		"updated_at": match.UpdatedAt.UnixMilli(),
	})

	for _, p := range match.Players {
		currDiceJSON, _ := json.Marshal(p.CurrDice)
		trueDiceJSON, _ := json.Marshal(p.TrueDice)
		sideDiceJSON, _ := json.Marshal(p.SideDice)

		pipe.HSet(ctx, playerKey(match.GameID, p.PlayerID), map[string]interface{}{
			"player_id": p.PlayerID.String(),
			"username": p.Username,
			"points": p.Points,
			"curr_dice": string(currDiceJSON),
			"true_dice": string(trueDiceJSON),
			"side_dice": string(sideDiceJSON),
			"true_dice_punish": p.TrueDicePunish,
			"connected": p.Connected,
		})

		horsesFields := make(map[string]interface{}, len(p.HorsePieces))

		for i, horse := range p.HorsePieces {
			horseJSON, err := json.Marshal(horse)
			if err != nil {
				return fmt.Errorf("marshal horse %d: %w", i, err)
			}
			horsesFields[strconv.Itoa(i)] = string(horseJSON)
		}
		pipe.HSet(ctx, horsesKey(match.GameID, p.PlayerID), horsesFields)
	}

	_, err := pipe.Exec(ctx)
	return err
}

func (gm *GameManager) updateCoins(ctx context.Context, players []models.PlayerState) error {
	playerIDs := make([]uuid.UUID, len(players))
	for i, player := range players {
		playerIDs[i] = player.PlayerID
	}

	// gm.db.WithContext(&models.User).

	return nil
}

func gameKey(gameID uuid.UUID) string {
	return fmt.Sprintf("game:%s", gameID)
}

func playerKey(gameID, playerID uuid.UUID) string {
	return fmt.Sprintf("game:%s:player:%s", gameID, playerID)
}

func horsesKey(gameID, playerID uuid.UUID) string {
	return fmt.Sprintf("game:%s:player:%s:horses", gameID, playerID)
}