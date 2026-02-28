package database

import (
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type RedisGameStateStorage struct {
	StateStorage *redis.Client
	// use redis hash do deal with data
}

func NewRedisGameStateStorage(redisClient *redis.Client) *RedisGameStateStorage {
	return &RedisGameStateStorage{
		StateStorage: redisClient,
	}
}

func (r *RedisGameStateStorage) GetState(gameID uuid.UUID) () {
	
}