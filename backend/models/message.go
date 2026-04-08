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

type ErrorInfo struct {
	Code int `json:"code"`
	Message string `json:"message"`
}

type UpdateMessage struct {
	GameID uuid.UUID `json:"game_id"`
	Type string `json:"type"`
	Payload any `json:"payload,omitempty"`
	Error *ErrorInfo `json:"error,omitempty"`
}