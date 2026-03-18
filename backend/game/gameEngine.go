package game

import (
	"github.com/honzie-y/horse-coin/backend/middleware"
	"github.com/honzie-y/horse-coin/backend/models"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type ActionHandler interface {
	Handle(message models.IncomingMessage, redis *redis.Client) (models.GenericUpdateMessage)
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


func (gm *GameEngine) HandleAction(message models.IncomingMessage) (models.GenericUpdateMessage) {
	return models.GenericUpdateMessage{}
}

func (gm *GameEngine) Register(action string, handler ActionHandler) {
	gm.handlers[action] = handler
}


