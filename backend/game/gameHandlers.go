package game

import "github.com/honzie-y/horse-coin/backend/models"

// Roll dice
type RollDiceHandler struct {}

func (h *RollDiceHandler) Handle(message *models.IncomingMessage, store GameStateStore) (*models.GenericUpdateMessage, error) {
	return nil, nil
}


// Place horses

type PlaceHorsesHandler struct {}

func (h *PlaceHorsesHandler) Handle(message *models.IncomingMessage, state GameStateStore) (*models.GenericUpdateMessage, error) {
	return nil, nil
}

// Walk horses
type WalkHorsesHandler struct {}

func (h *WalkHorsesHandler) Handle(message *models.IncomingMessage, state GameStateStore) (*models.GenericUpdateMessage, error) {
	return nil, nil
}
