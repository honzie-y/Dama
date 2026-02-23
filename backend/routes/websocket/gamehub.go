package routes

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/google/uuid"
)

type GameHub struct {
	ID uuid.UUID
	Clients map[uuid.UUID]*Client
	Broadcast chan []byte
	Register chan *Client
	Unregister chan *Client
	mu sync.RWMutex
}

type WSMessage struct {
	Type string `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type ErrorMessage struct {
	Code string `json:"code"`
	Message string `json:"message"`
}

func NewGameHub(gameID uuid.UUID) *GameHub {
	return &GameHub{
		ID: gameID,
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
			log.Printf("player %s joined game %s", client.ID, h.ID)

			h.BroadcastJSON("PLAYER_JOINED", map[string]string{"player_id": client.ID.String()})
		
		case client := <- h.Unregister:
			h.mu.Lock()
			if _, ok := h.Clients[client.ID]; ok {
				delete(h.Clients, client.ID)
				close(client.Send)
			}
			h.mu.Unlock()
			log.Printf("player %s left game %s", client.ID, h.ID)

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
	var msg WSMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		h.SendError(client, "INVALID_MESSAGE", "could not parse message")
		return
	}

	// TO DO: Design all the action types and finish this
	switch msg.Type {

	}
}



func (h *GameHub) BroadcastJSON(msgType string, payload interface{}) {
	data, _ := json.Marshal(payload)
	msg, _ := json.Marshal(WSMessage{
		Type: msgType,
		Payload: data,
	})

	h.Broadcast <- msg
}

func (h *GameHub) SendToClient(client *Client, msgType string, payload interface{}) {
	data, _ := json.Marshal(payload)
	msg, _ := json.Marshal(WSMessage{
		Type: msgType,
		Payload: data,
	})
	select {
	case client.Send <- msg:
	default:
		// buffer full
	}
}

func (h *GameHub) SendError(client *Client, code, message string) {
	h.SendToClient(client, "ERROR", ErrorMessage{
		Code: code,
		Message: message,
	})
}
