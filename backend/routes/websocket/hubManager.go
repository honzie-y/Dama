package routes

import (
	"sync"

	"github.com/google/uuid"
)

type HubManager struct {
	hubs map[uuid.UUID]*GameHub
	mu sync.RWMutex
}