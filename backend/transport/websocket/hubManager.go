package ws

import (
	"sync"

	"github.com/google/uuid"
)

type HubManager struct {
	hubs map[uuid.UUID]bool
	mu sync.Mutex
}


func NewHubManager() *HubManager {
	return &HubManager{
		hubs: make(map[uuid.UUID]bool),
	}
}


func (m *HubManager) addHub(gameID uuid.UUID) {
	m.mu.Lock()
	m.hubs[gameID] = true
	m.mu.Unlock()
}

func (m *HubManager) removeHub(gameID uuid.UUID) {
	m.mu.Lock()
	delete(m.hubs, gameID)
	m.mu.Unlock()
}

