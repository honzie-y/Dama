package ws

import "github.com/google/uuid"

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

func (gm *GameManager) removeUnassignedClient(playerID uuid.UUID) {
	gm.clientMu.Lock()
	defer gm.clientMu.Unlock()
	delete(gm.unassignedClients, playerID)
}

func (gm *GameManager) registerClientsToHub(clients []*Client, hub *GameHub) {
	for _, client := range clients {
		client.Hub = hub
		hub.Register <- client
	}
}