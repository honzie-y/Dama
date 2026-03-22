package game

import (
	"github.com/honzie-y/horse-coin/backend/models"
	"github.com/redis/go-redis/v9"
)

/* ----- Walk Horses ----- */
type WalkHorsesHandler struct {}

func (h *WalkHorsesHandler) Handle(message *models.IncomingMessage, store *redis.Client) (*models.GenericUpdateMessage, error) {
	return nil, nil
}

func calculateWalkOptions() {}

func updateStateAfterWalk() {}
/* ----- End of Walk Horses ----- */