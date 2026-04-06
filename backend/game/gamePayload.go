package game

import (
	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/models"
)

type GameAction string

/* type for game actions */
const (
	rollDices GameAction = "roll_dices"
	rollDicesTwoPlayers GameAction = "roll_dices_two_players"
	placeHorses GameAction = "place_horses"
	chooseHorsesToWalk GameAction = "choose_horses_to_walk"
	win GameAction = "win"
)

/* type for generic update messages */
const (
	rollDicesUpdateType string = "roll_dices_update"
	placeHorsesUpdateType string = "place_horses_update"
	walkHorsesUpdateType string = "walk_horses_update"
	hasWinnerUpdateType string = "has_winner_update"
)

// for move motive
const (
	guiCaiBySelf string = "gui_cai_by_self"
	trueDiceBySelf = "true_dice_by_self"
	sideDiceBySelf = "side_dice_by_self"
	trueDiceByOther = "true_dice_by_other"
	sideDiceByOther = "side_dice_by_other"
	faCaiByLast = "fa_cai_by_last"
	trueHitByNext = "true_hit_by_next"
	sideHitByNext = "side_hit_by_next"
	normalMove = "normal_move"
)

const (
	lxjNest int = 9
	ymgNest = 18
	qyjNest = 27
	syjNest = 36
	hggNest = 45
	tpsNest = 54
	tsjNest = 63
	qjyNest = 72
	flyNest = 81
)


/* structs for update and next action */
type handlePayload struct {
	Update any `json:"update"`
	Next any `json:"next"`
}

type moveHorses struct {
	HorsePieces []int `json:"horse_pieces"`
	Steps int `json:"steps"`
	FinalPosition int `json:"final_position"`
}

type attackedHorses struct {
	PlayerID uuid.UUID `json:"player_id"`
	HorsePieces []int `json:"horses_pieces"`
}

type rollDicesUpdate struct {
	UpdateOf GameAction `json:"update_of"`
	PlayerID uuid.UUID `json:"player_id"`
	Points int `json:"points"`
	DicesInfo DicesInfo `json:"dices"`
}

type rollDicesTwoPlayersUpdate struct {
	UpdateOf GameAction `json:"update_of"`
	PlayerOneID uuid.UUID `json:"player_one_id"`
	PointsOne int `json:"points_one"`
	PlayerTwoID uuid.UUID `json:"player_two_id"`
	PointsTwo int `json:"points_two"`
	DicesInfo DicesInfo `json:"dices_info"`
}

type placeHorsesUpdate struct {
	UpdateOf GameAction `json:"update_of"`
	PlayerID uuid.UUID `json:"player_id"`
	Points int `json:"points"`
	PlaceHorses moveHorses `json:"place_horses"`
	AttackedHorses attackedHorses `json:"attacked_horses"`
}

type walkHorsesUpdate struct {
	UpdateOf GameAction `json:"update_of"`
	PlayerID uuid.UUID `json:"player_id"`
	Points int `json:"points"`
	WalkHorses moveHorses `json:"walk_horses"`
	AttackedHorses attackedHorses `json:"attacked_horses"`
}

type nextAction struct {
	PlayerID uuid.UUID `json:"player_id"`
	Action GameAction `json:"action"`
}

type winAction struct {
	PlayersFinalCoins []models.FinalCoins `json:"players_final_coins"`
	Action GameAction `json:"action"`
}

/* structs for incoming payload */
type rolledDices struct {
	Dices [3]int `json:"dices"`
	DicesInfo `json:"dices_info"`
}

type chosenHorsesToWalk struct {
	HorsePieces []int `json:"horse_pieces"`
}



