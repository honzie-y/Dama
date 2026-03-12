package ws

import "github.com/google/uuid"

func (gm *GameManager) createNewHub(gameID uuid.UUID) *GameHub {
	h := NewGameHub(gameID)
	go h.Run()
	return h
}

// func (gm *GameManager) RemoveHub(gameID uuid.UUID) {
// 	gm.hubMu.Lock()
// 	defer gm.hubMu.Unlock()
// 	delete(gm.hubs, gameID)
// }