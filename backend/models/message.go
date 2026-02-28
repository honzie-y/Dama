package models

import (
	"encoding/json"

	"github.com/google/uuid"
)

type IncomingMessage struct {
	Type string `json:"type"`
	PlayerID uuid.UUID `json:"player_id"`
	Payload json.RawMessage `json:"payload"`
}

type ErrorMessage struct {
	Code string `json:"code"`
	Message string `json:"message"`
}

type GenericUpdateMessage struct {
	Type string `json:"type"`
	Payload json.RawMessage `json:"payload"`
}