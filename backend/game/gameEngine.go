package game

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/middleware"
	"github.com/honzie-y/horse-coin/backend/models"
	ws "github.com/honzie-y/horse-coin/backend/transport/websocket"
)

type GameStateStore interface {
	// TO DO: change based on redis Hset
	GetState(ctx context.Context, gameID uuid.UUID) (*models.GameState, error)
	SaveState(gameID uuid.UUID, state string) error
	DeleteState(gameID uuid.UUID) error
}

type ActionHandler interface {
	Handle(message *ws.IncomingMessage) (*ws.GenericUpdateMessage, error)
}

type GameEngine struct {
	chain *middleware.WSMiddlewareChain
	store GameStateStore
	handlers map[string]ActionHandler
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
		CurrentTurn: playerID,
		Status: "waiting",
		Round: 0,
		UpdatedAt: time.Now(),
	}, nil
}


