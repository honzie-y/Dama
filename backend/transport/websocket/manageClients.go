package ws

import (
	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/models"
)

func (gm *GameManager) AddUnassignedClient(client *Client, playerID uuid.UUID) {
	gm.clientMu.Lock()
	defer gm.clientMu.Unlock()
	gm.unassignedClients[playerID] = client
}

func (gm *GameManager) getUnassignedClient(playerID uuid.UUID) *Client {
	gm.clientMu.RLock()
	defer gm.clientMu.RUnlock()
	c, _ := gm.unassignedClients[playerID]
	return c
}

func (gm *GameManager) getUnassignedClientsFromNewMatch(players []models.PlayerState) []*Client {
	gm.clientMu.RLock()
	defer gm.clientMu.RUnlock()
	clients := make([]*Client, len(players))
	for i, player := range players {
		clients[i] = gm.unassignedClients[player.PlayerID]
	}
	return clients
}

func (gm *GameManager) removeUnassignedClient(playerID uuid.UUID) {
	gm.clientMu.Lock()
	defer gm.clientMu.Unlock()
	delete(gm.unassignedClients, playerID)
}

func (gm *GameManager) batchRemoveAssignedClients(players []models.PlayerState) {
	gm.clientMu.Lock()
	defer gm.clientMu.Unlock()
	for _, player := range players {
		delete(gm.unassignedClients, player.PlayerID)
	}
}

func (gm *GameManager) registerClientsToHub(clients []*Client, hub *GameHub) {
	for _, client := range clients {
		client.Hub = hub
		hub.Register <- client
	}
}