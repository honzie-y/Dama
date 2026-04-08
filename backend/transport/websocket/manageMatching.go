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
				GainedCoins: 0,
				LatestDice: [3]int{},
				DiceM: 0,
				TrueDice: [3]int{},
				SideDice: make([][3]int, 0),
				Connected: true,
			})
		}
		matches = append(matches, models.GameState{
			GameID: uuid.New(),
			GameLevel: level,
			GameSize: size,
			TotalCoins: size * levelCoinsMap[level],
			Bot: false,
			Players: playersInMatch,
			MoveOwner: uuid.Nil,
			MoveMotive: "",
			MoveTimes: 0,
			MoveHorsesNum: 0,
			MoveSteps: 0,
			DiceOwner: playersInMatch[0].PlayerID,
			DiceTimes: 1,
			TrueSideHits: 0,
			HGGFirstPasser: uuid.Nil,
			Winner: uuid.Nil,
			Round: 0,
			Board: [91]models.Cell{},
			Status: "active",
			UpdatedAt: time.Now(),
			UpdateVer: 0,
		})
	}
	return matches
}

// save the whole state in one json blob
func (gm *GameManager) saveNewMatch(ctx context.Context, match models.GameState) error {
	matchJSON, err := json.Marshal(match)
	if err != nil {
		return err
	}
	return gm.store.Set(ctx, gameKey(match.GameID), matchJSON, 0).Err()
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