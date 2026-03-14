package game

import "github.com/honzie-y/horse-coin/backend/models"

/* ----- Roll Dice ----- */ 
type RollDiceHandler struct {}

func (h *RollDiceHandler) Handle(message *models.IncomingMessage, store GameStateStore) (*models.GenericUpdateMessage, error) {
	
	return nil, nil
}
/* ----- End of Roll Dice ----- */



/* ----- Place Horses ----- */
type PlaceHorsesHandler struct {}

func (h *PlaceHorsesHandler) Handle(message *models.IncomingMessage, state GameStateStore) (*models.GenericUpdateMessage, error) {
	return nil, nil
}

func calculatePlaceResult() {}

func updateStateAfterPlace() {}
/* ----- End of Place Horses ----- */



/* ----- Walk Horses ----- */
type WalkHorsesHandler struct {}

func (h *WalkHorsesHandler) Handle(message *models.IncomingMessage, state GameStateStore) (*models.GenericUpdateMessage, error) {
	return nil, nil
}

func calculateWalkOptions() {}

func updateStateAfterWalk() {}
/* ----- End of Walk Horses ----- */
