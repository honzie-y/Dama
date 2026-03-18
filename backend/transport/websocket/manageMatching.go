package ws

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/models"
	"gorm.io/gorm"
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
				TrueDice: [3]int{},
				SideDice: make([][3]int, 0),
				Connected: false,
			})
		}
		matches = append(matches, models.GameState{
			GameID: uuid.New(),
			GameLevel: level,
			GameSize: size,
			TotalCoins: size * levelCoinsMap[level],
			Bot: false,
			Players: playersInMatch,
			DiceOwner: playersInMatch[0].PlayerID,
			CurrDice: [3]int{},
			DiceTimes: 1,
			Round: 0,
			Board: [91]models.Cell{},
			Status: "active",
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

	boardJSON, _ := json.Marshal(match.Board)
	currDiceJSON, _ := json.Marshal(match.CurrDice)

	playerIDsJSON, _ := json.Marshal(playerIDs)
	pipe.HSet(ctx, gameKey(match.GameID), map[string]interface{}{
		"game_id": match.GameID.String(),
		"game_level": match.GameLevel,
		"game_size": match.GameSize,
		"total_coins": match.TotalCoins,
		"bot": match.Bot,
		"player_ids": string(playerIDsJSON),
		"dice_owner": match.Players[0].PlayerID.String(),
		"curr_dice": string(currDiceJSON),
		"dice_times": match.DiceTimes,
		"round": match.Round,
		"board": string(boardJSON),
		"status": match.Status,
		"updated_at": match.UpdatedAt.UnixMilli(),
	})

	for _, p := range match.Players {
		trueDiceJSON, _ := json.Marshal(p.TrueDice)
		sideDiceJSON, _ := json.Marshal(p.SideDice)
		horsePiecesJSON, _ := json.Marshal(p.HorsePieces)


		pipe.HSet(ctx, playerKey(match.GameID, p.PlayerID), map[string]interface{}{
			"player_id": p.PlayerID.String(),
			"username": p.Username,
			"horse_pieces": string(horsePiecesJSON),
			"points": p.Points,
			"true_dice": string(trueDiceJSON),
			"side_dice": string(sideDiceJSON),
			"connected": p.Connected,
		})
	}

	_, err := pipe.Exec(ctx)
	return err
}

func (gm *GameManager) updateCoins(ctx context.Context, players []models.PlayerState, level string) error {
	playerIDs := make([]uuid.UUID, len(players))
	for i, player := range players {
		playerIDs[i] = player.PlayerID
	}

	result := gm.db.WithContext(ctx).Model(&models.User{}).Where("user_id IN ?", playerIDs).Update("game_coins", gorm.Expr("game_coins - ?", levelCoinsMap[level]))

	return result.Error
}

func (gm *GameManager) initState(match models.GameState, hub *GameHub) {
	hub.BroadcastJSON("START_GAME", match)
}

func gameKey(gameID uuid.UUID) string {
	return fmt.Sprintf("game:%s", gameID)
}

func playerKey(gameID, playerID uuid.UUID) string {
	return fmt.Sprintf("game:%s:player:%s", gameID, playerID)
}