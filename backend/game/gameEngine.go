package game

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/middleware"
	"github.com/honzie-y/horse-coin/backend/models"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type ActionHandler interface {
	Handle(message models.IncomingMessage, redis *redis.Client) (models.UpdateMessage)
}

// concurrency issue?
type GameEngine struct {
	chain *middleware.WSMiddlewareChain
	store *redis.Client
	db *gorm.DB
	handlers map[string]ActionHandler
}

type GameType struct {
	GameSize int
	GameLevel string
}

func NewGameEngine(chain *middleware.WSMiddlewareChain, redis *redis.Client, db *gorm.DB) *GameEngine {
	return &GameEngine{
		chain: chain,
		store: redis,
		db: db,
		handlers: make(map[string]ActionHandler),
	}
}


func (gm *GameEngine) HandleAction(message models.IncomingMessage) (models.UpdateMessage) {
	return gm.chain.Execute(message, func(message models.IncomingMessage) models.UpdateMessage {
		handler, exists := gm.handlers[message.Type]
		if !exists {
			return sendError(message.GameID, 1007, "Invalid action type")
		}

		resp := handler.Handle(message, gm.store)
		if resp.Type == "corrupt" {
			log.Printf("[CORRUPT] Game corruption in game %s\n", message.GameID)
			gm.terminateGame(message.GameID)
		}

		if resp.Type == hasWinnerUpdateType {
			err := gm.saveGameResult(message.GameID)
			if err != nil {
				return sendError(message.GameID, 1011, "Failed to save game result")
			}
		}

		return resp
	})
}

func (gm *GameEngine) Register(action string, handler ActionHandler) {
	gm.handlers[action] = handler
}


func (gm *GameEngine) terminateGame(gameID uuid.UUID) {
	ctx, cancel := context.WithTimeout(context.Background(), 20 * time.Second)
	defer cancel()

	result, err := gm.store.Del(ctx, gameKey(gameID)).Result()
	if err != nil {
		log.Printf("[Error] Error %s when deleting game %s\n", err.Error(), gameID)
	} else {
		log.Printf("[SUCCESS] Terminated game %s, deleted %d key\n", gameID, result)
	}
}

func (gm *GameEngine) saveGameResult(gameID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60 * time.Second)
	defer cancel()

	match, err := getGameState(ctx, gameID, gm.store)
	if err == redis.Nil || err != nil {
		return fmt.Errorf("[ERROR] Failed to fetch %s game state from redis", gameID)
	}

	playersNum := len(match.Players)

	var gameResult models.GameRecord
	gamePlayers := make([]models.GamePlayerRecord, 0, playersNum)

	gameResult.GameID = match.GameID
	gameResult.GameLevel = match.GameLevel
	gameResult.GameSize = match.GameSize
	gameResult.Bot = match.Bot
	gameResult.Winner = match.Winner

	for _, player := range match.Players {
		gamePlayers = append(gamePlayers, models.GamePlayerRecord{
			GameID: match.GameID,
			PlayerID: player.PlayerID,
			Points: player.Points,
			Coins: player.GainedCoins,
		})
	}

	err = gm.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).Create(&gameResult).Error; err != nil {
			return err
		}

		if err:= tx.CreateInBatches(&gamePlayers, playersNum).Error; err != nil {
			return err
		}
		return nil
	})

	return err
}


