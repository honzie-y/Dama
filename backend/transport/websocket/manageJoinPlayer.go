package ws

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/models"
	"github.com/redis/go-redis/v9"
)

type JoinPlayer struct {
	PlayerID uuid.UUID `json:"player_id"`
	Username string `json:"username"`
	GameSize int `json:"game_size"`
}

func (gm *GameManager) Join(ctx context.Context, p JoinPlayer, level string) error {
	data, _ := json.Marshal(p)
	return gm.store.ZAdd(ctx, "queue:"+level, redis.Z{
		Score: float64(time.Now().UnixMilli()),
		Member: data,
	}).Err()
}

func (gm *GameManager) getAllJoinPlayersOfLevel(ctx context.Context, level string) ([]JoinPlayer, error) {
	results, err := gm.store.ZRangeArgs(ctx, redis.ZRangeArgs{
		Key: "queue:"+level,
		ByScore: true,
		Start: "-inf",
		Stop: "+inf",
		Count: 60,
	}).Result()

	if err != nil {
		return nil, err
	}

	players := make([]JoinPlayer, 0, len(results))
	for _, r := range results {
		var p JoinPlayer
		json.Unmarshal([]byte(r), &p)
		players = append(players, p)
	}
	return players, nil
}



func (gm *GameManager) removeJoinPlayers(ctx context.Context, level string, size int, players []models.PlayerState) (bool, error) {
	joinPlayers := make([]JoinPlayer, 0, len(players))
	for _, p := range players {
		joinPlayers = append(joinPlayers, JoinPlayer{
			PlayerID: p.PlayerID,
			Username: p.Username,
			GameSize: size,
		})
	}

	script := redis.NewScript(`
		for i = 1, #ARGV do
			local score = redis.call('ZSCORE', KEYS[1], ARGV[i])
			if not score then
				return 0
			end
		end

		for i = 1, #ARGV do
			redis.call('ZREM', KEYS[1], ARGV[i])
		end
		return 1
	`)

	args := make([]interface{}, len(joinPlayers))
	for i, p := range joinPlayers {
		data, _ := json.Marshal(p)
		args[i] = string(data)
	}

	result, err := script.Run(ctx, gm.store, []string{"queue"+ level}, args...).Int()
	return result == 1, err
}