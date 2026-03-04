package ws

import "github.com/google/uuid"

func (gm *GameManager) createNewHub(gameID uuid.UUID) *GameHub {
	gm.hubMu.Lock()
	defer gm.hubMu.Unlock()
	h := NewGameHub(gameID)
	gm.hubs[gameID] = h
	go h.Run()
	return h
}

func (gm *GameManager) removeHub(gameID uuid.UUID) {
	gm.hubMu.Lock()
	defer gm.hubMu.Unlock()
	delete(gm.hubs, gameID)
}