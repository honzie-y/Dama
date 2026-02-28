package game

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/middleware"
	"github.com/honzie-y/horse-coin/backend/models"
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
	handlers map[string]ActionHandler
}

type GameType struct {
	GameSize int
	GameLevel string
}

func NewGameEngine(chain *middleware.WSMiddlewareChain, store GameStateStore) *GameEngine {
	return &GameEngine{
		chain: chain,
		store: store,
		handlers: make(map[string]ActionHandler),
	}
}


func (e *GameEngine) GetGameState(ctx context.Context, gameID uuid.UUID) (*models.GameState, error) {
	return e.store.GetState(ctx, gameID)
}

func (e *GameEngine) SaveGameState(ctx context.Context, state *models.GameState) error {

	// TO DO
	return nil
}

func (e *GameEngine) CreateGame(ctx context.Context, gameID uuid.UUID, gameType GameType, playerID uuid.UUID, bot bool) (*models.GameState, error) {
	
	// TO DO
	players := make([]models.PlayerState, 0)

	firstPlayer := models.PlayerState{

	}

	players = append(players, firstPlayer)

	return &models.GameState{
		GameID: gameID,
		GameLevel: gameType.GameLevel,
		GameSize: gameType.GameSize,
		Bot: bot,
		Players: players,
		CurrTurn: playerID,
		Status: "waiting",
		Round: 0,
		UpdatedAt: time.Now(),
	}, nil
}

func (e *GameEngine) HandleAction(message *models.IncomingMessage) (*models.GenericUpdateMessage, error) {
	return nil, nil
}


