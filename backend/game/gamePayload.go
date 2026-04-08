package game

import (
	"github.com/google/uuid"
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

/* type for update messages */
const (
	rollDicesUpdateType string = "roll_dices_update"
	placeHorsesUpdateType string = "place_horses_update"
	walkHorsesUpdateType string = "walk_horses_update"
	hasWinnerUpdateType string = "has_winner_update"
	// "corrupt"
	// "error"
)

// explanation to players for dices
const (
	
)


// for move motive
const (
	guiCaiBySelf string = "gui_cai_by_self"
	trueDiceBySelf string = "true_dice_by_self"
	sideDiceBySelf string = "side_dice_by_self"
	trueDiceByOther string = "true_dice_by_other"
	sideDiceByOther string = "side_dice_by_other"
	faCaiByLast string = "fa_cai_by_last"
	trueHitByNext string = "true_hit_by_next"
	sideHitByNext string = "side_hit_by_next"
	normalMove string = "normal_move"
)

const (
	lxjNest int = 9
	ymgNest int = 18
	qyjNest int = 27
	syjNest int = 36
	hggNest int = 45
	tpsNest int = 54
	tsjNest int = 63
	qjyNest int = 72
	flyNest int = 81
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

// change
type rollDicesUpdate struct {
	UpdateOf GameAction `json:"update_of"`
	PlayerID uuid.UUID `json:"player_id"`
	Points int `json:"points"`
	DicesInfo DicesInfo `json:"dices"`
	UpdateVer int `json:"update_ver"`
}

type rollDicesTwoPlayersUpdate struct {
	UpdateOf GameAction `json:"update_of"`
	PlayerOneID uuid.UUID `json:"player_one_id"`
	PointsOne int `json:"points_one"`
	PlayerTwoID uuid.UUID `json:"player_two_id"`
	PointsTwo int `json:"points_two"`
	DicesInfo DicesInfo `json:"dices_info"`
	UpdateVer int `json:"update_ver"`
}

type placeHorsesUpdate struct {
	UpdateOf GameAction `json:"update_of"`
	PlayerID uuid.UUID `json:"player_id"`
	Points int `json:"points"`
	PlaceHorses moveHorses `json:"place_horses"`
	AttackedHorses attackedHorses `json:"attacked_horses"`
	UpdateVer int `json:"update_ver"`
}

type walkHorsesUpdate struct {
	UpdateOf GameAction `json:"update_of"`
	PlayerID uuid.UUID `json:"player_id"`
	Points int `json:"points"`
	WalkHorses moveHorses `json:"walk_horses"`
	AttackedHorses attackedHorses `json:"attacked_horses"`
	UpdateVer int `json:"update_ver"`
}

type nextAction struct {
	PlayerID uuid.UUID `json:"player_id"`
	Action GameAction `json:"action"`
}

type winAction struct {
	PlayersFinalCoins []FinalCoins `json:"players_final_coins"`
	Action GameAction `json:"action"`
}

type FinalCoins struct {
	PlayerID uuid.UUID `json:"player_id"`
	Coins int `json:"coins"`
}

/* structs for incoming payload */
type rolledDices struct {
	Dices [3]int `json:"dices"`
	DicesInfo `json:"dices_info"`
}

type chosenHorsesToWalk struct {
	HorsePieces []int `json:"horse_pieces"`
}



