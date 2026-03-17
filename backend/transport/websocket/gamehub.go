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
	stop chan struct{}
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
			close(client.send)
		}
		h.Clients = nil
		h.mu.Unlock()
	}()

	for {
		select {
		case <- h.stop:
			log.Printf("game hub %s shut down...\n", h.gameID)
			return
		case client := <- h.Register:
			h.mu.Lock()
			h.Clients[client.id] = client
			h.mu.Unlock()
			log.Printf("player %s joined game %s", client.id, h.gameID)

			h.BroadcastJSON("PLAYER_JOINED", map[string]string{"player_id": client.id.String()})
		
		case client := <- h.Unregister:
			h.mu.Lock()
			if _, ok := h.Clients[client.id]; ok {
				delete(h.Clients, client.id)
				close(client.send)
			}
			h.mu.Unlock()
			log.Printf("player %s left game %s", client.id, h.gameID)

			h.BroadcastJSON("PLAYER_LEFT", map[string]string{"player_id": client.id.String()})
		
		case message := <- h.Broadcast:
			h.mu.RLock()
			for id, client := range h.Clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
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
		GameID: h.gameID,
		Type: msgType,
		Payload: data,
	})

	h.Broadcast <- msg
}

func (h *GameHub) SendToClient(client *Client, msgType string, payload interface{}) {
	data, _ := json.Marshal(payload)
	msg, _ := json.Marshal(models.GenericUpdateMessage{
		GameID: h.gameID,
		Type: msgType,
		Payload: data,
	})
	select {
	case client.send <- msg:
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

// TO DO: Need a function on game end probably
func (h *GameHub) Shutdown() {
	for _, client := range h.Clients {
		client.close()
	}
	close(h.stop)
}
