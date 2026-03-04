package ws

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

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


// change the size for players if enough time has passed



func (gm *GameManager) removeJoinPlayers(ctx context.Context, level string, players []JoinPlayer) (bool, error) {
	script := redis.NewScript(`
		for i, member in ipairs(ARGV) do
			local removed = redis.call('ZREM', KEYS[1], member)
			if removed == 0 then
				return 0
			end
		end
		return 1
	`)

	args := make([]interface{}, len(players))
	for i, p := range players {
		data, _ := json.Marshal(p)
		args[i] = string(data)
	}

	result, err := script.Run(ctx, gm.store, []string{"queue"+ level}, args...).Int()
	return result == 1, err
}