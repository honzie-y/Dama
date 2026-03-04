package ws

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/game"
	"github.com/honzie-y/horse-coin/backend/models"
)

type GameHub struct {
	gameID uuid.UUID
	Clients map[uuid.UUID]*Client
	Broadcast chan []byte
	Register chan *Client
	Unregister chan *Client
	engine *game.GameEngine
	mu sync.RWMutex
}

func NewGameHub(gameID uuid.UUID) *GameHub {
	return &GameHub{
		gameID: gameID,
		Clients: make(map[uuid.UUID]*Client),
		Broadcast: make(chan []byte, 256),
		Register: make(chan *Client),
		Unregister: make(chan *Client),
	}
}

func (h *GameHub) Run() {
	defer func() {
		h.mu.Lock()
		for _, client := range h.Clients {
			close(client.Send)
		}
		h.Clients = nil
		h.mu.Unlock()
	}()

	for {
		select {
		case client := <- h.Register:
			h.mu.Lock()
			h.Clients[client.ID] = client
			h.mu.Unlock()
			log.Printf("player %s joined game %s", client.ID, h.gameID)

			h.BroadcastJSON("PLAYER_JOINED", map[string]string{"player_id": client.ID.String()})
		
		case client := <- h.Unregister:
			h.mu.Lock()
			if _, ok := h.Clients[client.ID]; ok {
				delete(h.Clients, client.ID)
				close(client.Send)
			}
			h.mu.Unlock()
			log.Printf("player %s left game %s", client.ID, h.gameID)

			h.BroadcastJSON("PLAYER_LEFT", map[string]string{"player_id": client.ID.String()})
		
		case message := <- h.Broadcast:
			h.mu.RLock()
			for id, client := range h.Clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(h.Clients, id)
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *GameHub) HandleMessage(client *Client, raw []byte) {
	var msg models.IncomingMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		h.SendError(client, 1007, "could not parse message")
		return
	}

	
}



func (h *GameHub) BroadcastJSON(msgType string, payload interface{}) {
	data, _ := json.Marshal(payload)
	msg, _ := json.Marshal(models.GenericUpdateMessage{
		Type: msgType,
		Payload: data,
	})

	h.Broadcast <- msg
}

func (h *GameHub) SendToClient(client *Client, msgType string, payload interface{}) {
	data, _ := json.Marshal(payload)
	msg, _ := json.Marshal(models.GenericUpdateMessage{
		Type: msgType,
		Payload: data,
	})
	select {
	case client.Send <- msg:
	default:
		// buffer full
	}
}

func (h *GameHub) SendError(client *Client, code int, message string) {
	h.SendToClient(client, "ERROR", models.ErrorMessage{
		Code: code,
		Message: message,
	})
}
