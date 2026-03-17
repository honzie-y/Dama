package ws

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/models"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type GameManager struct {
	store *redis.Client
	db *gorm.DB

	gameLevels []string

	clientMu sync.RWMutex
	unassignedClients map[uuid.UUID]*Client
	
	// hubMu sync.Mutex
	// hubs map[uuid.UUID]*GameHub
}


func NewGameManager(redis *redis.Client, db *gorm.DB) *GameManager {
	return &GameManager{
		store: redis,
		db: db,
		gameLevels: []string{"easy", "medium", "hard"},
		unassignedClients: make(map[uuid.UUID]*Client),
		// hubs: make(map[uuid.UUID]*GameHub),
	}
}

/* Game Matching Logic

*/
func (gm *GameManager) Start(ctx context.Context) {
	for _, level := range gm.gameLevels {
		go func(l string) {
			for {
				allPlayers, _ := gm.getAllJoinPlayersOfLevel(ctx, l)
				playersBySize := groupBySize(allPlayers)
				for size, players := range playersBySize {
					matches := findMatches(players, l, size)
					for _, match := range matches {
						success, err := gm.removeJoinPlayers(ctx, level, size, match.Players)
						if err != nil || success {
							log.Printf("Error in removing assigned players in match %s", match.GameID)
							continue
						} 
						err = gm.saveNewMatch(ctx, match)
						if err != nil {
							log.Printf("Error in saving the new match %s", match.GameID)
							for _, player := range match.Players {
								gm.sendError(player.PlayerID, 1011, "Failed to make a match")
							}
						} else {
							gm.updateCoins(ctx, match.Players, l)
							newHub := gm.createNewHub(match.GameID)
							clients := gm.getUnassignedClientsFromNewMatch(match.Players)
							gm.registerClientsToHub(clients, newHub)
							gm.initState(match, newHub)
						}
						gm.batchRemoveClients(match.Players)
					}
				}
				time.Sleep(2 * time.Second)
			}
		}(level)
	}
}

func (gm *GameManager) sendError(playerID uuid.UUID, code int, errMessage string) {
	message := models.ErrorMessage{
		Code: code,
		Message: errMessage,
	}
	messageJSON, _ := json.Marshal(message)
	gm.clientMu.RLock()
	c, ok := gm.unassignedClients[playerID]
	gm.clientMu.RUnlock()

	if ok {
		c.send <- messageJSON
	}
}
