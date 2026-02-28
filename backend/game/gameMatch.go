package game

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type JoinPlayer struct {
	PlayerID uuid.UUID `json:"player_id"`
	GameSize int `json:"game_size"`
}

type MatchMaker struct {
	store *redis.Client
	gameLevels []string
}

type JoinResult struct {
	GameID uuid.UUID `json:"game_id"`
	IsReady bool `json:"is_ready"`
}

func NewMatchMaker(redis *redis.Client) *MatchMaker {
	return &MatchMaker{
		store: redis,
		gameLevels: []string{"easy", "medium", "hard"},
	}
}

func (mm *MatchMaker) Join(ctx context.Context, p JoinPlayer, level string) error {
	data, _ := json.Marshal(p)
	return mm.store.ZAdd(ctx, "queue:"+level, redis.Z{
		Score: float64(time.Now().UnixMilli()),
		Member: data,
	}).Err()
}


