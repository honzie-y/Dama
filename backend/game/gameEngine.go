package game

import (
	"context"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/middleware"
	"github.com/honzie-y/horse-coin/backend/models"
	"gorm.io/gorm"
)

type GameStateStore interface {
	// TO DO: change based on redis Hset
	GetState(ctx context.Context, gameID uuid.UUID) (*models.GameState, error)
	SaveState(ctx context.Context, gameID uuid.UUID, state string) error
	DeleteState(ctx context.Context, gameID uuid.UUID) error
}

type ActionHandler interface {
	Handle(message *models.IncomingMessage, store GameStateStore) (*models.GenericUpdateMessage, error)
}

// concurrency issue?
type GameEngine struct {
	chain *middleware.WSMiddlewareChain
	store GameStateStore
	db *gorm.DB
	handlers map[string]ActionHandler
}

type GameType struct {
	GameSize int
	GameLevel string
}

func NewGameEngine(chain *middleware.WSMiddlewareChain, store GameStateStore, db *gorm.DB) *GameEngine {
	return &GameEngine{
		chain: chain,
		store: store,
		db: db,
		handlers: make(map[string]ActionHandler),
	}
}


func (e *GameEngine) HandleAction(message *models.IncomingMessage) (*models.GenericUpdateMessage, error) {
	return nil, nil
}


