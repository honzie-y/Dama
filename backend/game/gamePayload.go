package game

import (
	"github.com/google/uuid"
)

type GameAction string

const (
	rollDices GameAction = "roll_dices"
	placeHorses GameAction = "place_horses"
	chooseHorsesToWalk GameAction = "choose_horses_to_walk"
)

type handlePayload struct {
	Update any `json:"update"`
	Next any `json:"next"`
}

type moveHorses struct {
	PlayerID uuid.UUID `json:"player_id"`
	HorsePieces []int `json:"horse_pieces"`
	Steps int `json:"steps"`
	FinalPosition int `json:"final_position"`
}

type AttackedHorses struct {
	PlayerID uuid.UUID `json:"player_id"`
	HorsePieces []int `json:"horses_pieces"`
}

type placeHorsesUpdate struct {
	UpdateOf GameAction `json:"update_of"`
	PlayerID uuid.UUID `json:"player_id"`
	Points int `json:"points"`
	PlaceHorses moveHorses `json:"place_horses"`
	AttackedHorses `json:"attacked_horses"`
}

type rollDicesUpdate struct {
	UpdateOf GameAction `json:"update_of"`
	PlayerID uuid.UUID `json:"player_id"`
	Points int `json:"points"`
	Dices DicesInfo `json:"dices"`
}

type rollDicesTwoPlayersUpdate struct {
	UpdateOf GameAction `json:"update_of"`
	PlayerOneID uuid.UUID `json:"player_one_id"`
	PointsOne int `json:"points_one"`
	PlayerTwoID uuid.UUID `json:"player_two_id"`
	PointsTwo int `json:"points_two"`
	Dices DicesInfo `json:"dices"`
}


type walkHorsesUpdate struct {
	UpdateOf GameAction `json:"update_of"`
	PlayerID uuid.UUID `json:"player_id"`
	Points int `json:"points"`
	WalkHorses moveHorses `json:"walk_horses"`
	AttackedHorses `json:"attacked_horses"`
}

type nextAction struct {
	PlayerID uuid.UUID `json:"player_id"`
	Action GameAction `json:"action"`
}



