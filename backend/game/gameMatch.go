package game

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/models"
)

type GameType struct {
	GameLevel string
	GameSize int
}

type MatchMaker struct {
	WaitingGames map[GameType][]uuid.UUID
	engine *GameEngine
	mu sync.Mutex
}

type JoinResult struct {
	GameID uuid.UUID `json:"game_id"`
	IsReady bool `json:"is_ready"`
}


func (m *MatchMaker) JoinOrCreate(ctx context.Context, playerID uuid.UUID, gameType GameType) (*JoinResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if games, ok := m.WaitingGames[gameType]; ok && len(games) > 0 {
		gameID := games[0]

		state, err := m.engine.GetGameState(ctx, gameID)
		if err != nil {
			m.WaitingGames[gameType] = games[1:]
		}

		state.Players = append(state.Players, models.PlayerState{
			// TO DO: Fill
		})

		isReady := len(state.Players) == state.GameSize
		
		if isReady {
			state.Status = "ready" // Maybe need to be changed
			m.WaitingGames[gameType] = games[1:]
		}

		if err := m.engine.SaveGameState(ctx, state); err != nil {
			return nil, err
		}

		return &JoinResult{
			GameID: gameID,
			IsReady: isReady,
		}, nil
	}

	return m.CreateNewGame(ctx, playerID, gameType)
}


func (m *MatchMaker) CreateNewGame(ctx context.Context, playerID uuid.UUID, gameType GameType) (*JoinResult, error) {
	gameID := uuid.New()

	state, err := m.engine.CreateGame(ctx, gameID, gameType, playerID, false)
	if err != nil {
		return nil, err
	}

	m.WaitingGames[gameType] = append(m.WaitingGames[gameType], state.GameID)

	return &JoinResult{
		GameID: gameID,
		IsReady: false,
	}, nil
}

func (m * MatchMaker) RemoveWaiting(gameID uuid.UUID, gameType GameType) {
	m.mu.Lock()
	defer m.mu.Unlock()

	games := m.WaitingGames[gameType]

	for i, id := range games {
		if id == gameID {
			m.WaitingGames[gameType] = append(games[:i], games[i+1:]...)
			break
		}
	}
}