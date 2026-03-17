package models

import (
	"encoding/json"

	"github.com/google/uuid"
)

type IncomingMessage struct {
	GameID uuid.UUID `json:"game_id"`
	Type string `json:"type"`
	PlayerID uuid.UUID `json:"player_id"`
	Payload json.RawMessage `json:"payload"`
}

type ErrorMessage struct {
	Code int `json:"code"`
	Message string `json:"message"`
}

type GenericUpdateMessage struct {
	GameID uuid.UUID `json:"game_id"`
	Type string `json:"type"`
	Payload json.RawMessage `json:"payload"`
}