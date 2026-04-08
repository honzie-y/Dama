package game

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/honzie-y/horse-coin/backend/models"
	"github.com/redis/go-redis/v9"
)

// Only need to check if someone wins when there are horses reaching the destination

type RollDiceHandler struct {}

/* NOTES: */
/* check action times first, then dice times */
/* Later: remember to parse the IncomingMessage early in the middleware */

func (h *RollDiceHandler) Handle(message models.IncomingMessage, store *redis.Client) (models.UpdateMessage) {
	var payload handlePayload

	var ctx, cancel = context.WithTimeout(context.Background(), time.Second*30)
	defer cancel()

	match, err := getGameState(ctx, message.GameID, store)

	if err == redis.Nil || err != nil {
		return sendError(message.GameID, 1011, err.Error())
	}

	currRoundOwnerIdx := match.Round % len(match.Players)

	// get the current player(aka DiceOwner) index
	diceOwnerIdx, err := getPlayerIndex(match.DiceOwner, &match)

	if err != nil {
			return sendError(message.GameID, 1011, "Internal Error: game state corruption")
	}

	if match.DiceOwner != message.PlayerID && currRoundOwnerIdx != diceOwnerIdx {
		return sendError(message.GameID, 1011, "Internal Error: game state corruption")
	}

	rolledDices, err := getRolledDicesInfo(message.Payload)
	if err != nil {
		return sendError(message.GameID, 1007, err.Error())
	}

	/* Update DiceOwner's LatestDice */
	match.Players[diceOwnerIdx].LatestDice = rolledDices.Dices
	/* Decrement DiceTimes by 1, indicates dices have been thrown */
	match.DiceTimes -= 1
	
	switch rolledDices.DicesInfo.Type {
	case "赏采":
		payload = handleShangCai(diceOwnerIdx, rolledDices, &match)
		// error handle
	case "罚采":
		payload = handleFaCai(diceOwnerIdx, rolledDices, &match)
	case "散采":
		payload = handleSanCai(diceOwnerIdx, rolledDices, &match)
	default:
		return sendError(message.GameID, 1011, "Internal Error")
	}

	/* update the latest update time */
	match.UpdatedAt = time.Now()

	err = saveGameState(ctx, message.GameID, match, store)

	if err != nil {
		return sendError(message.GameID, 1011, err.Error())
	}

	return models.UpdateMessage{
		GameID: message.GameID,
		Type: rollDicesUpdateType,
		Payload: payload,
	}
}

/* ----- Handlers for Three Types of Cai ----- */
/*	Handle Shang Cai
	Update Logic:
	* check dices N => increment N points of the dice owner
	* set the move owner to dice owner and move times to 1
	* check HHGC => increment MoveTimes in Game State by 1 if true
	
	Next Action:
	check move owner's all horses on board => 
	* true => choose horses to walk
	* false => place horses
*/
func handleShangCai(diceOwnerIdx int, rolledDices rolledDices, match *models.GameState) (handlePayload) {
	var update rollDicesUpdate
	var next nextAction

	_, diceOwnerTOS := isDiceOwnerTrueOrSide(diceOwnerIdx, rolledDices, match)

	/* increment Points of the Player */
	match.Players[diceOwnerIdx].Points += rolledDices.N

	/* set Move Owner and Move Times */
	match.MoveOwner = match.DiceOwner
	match.MoveMotive = normalMove
	match.MoveTimes = 1
	match.MoveHorsesNum = rolledDices.N
	match.MoveSteps = rolledDices.M

	/* increment Move Horses by 2 if rolledDices is dice owner's side dice */
	if diceOwnerTOS == "side" {
		match.MoveHorsesNum += 2
	}

	/* increment MoveTimes by 1 If ShangCai is HHGC */
	if rolledDices.HHGC {
		match.MoveMotive = guiCaiBySelf
		match.MoveTimes++
	}

	/* check if all the horse pieces are on the board */
	allHorsesOnBoard := checkAllHorsesOnBoard(match.Players[diceOwnerIdx].HorsePieces)

	match.UpdateVer++

	update = rollDicesUpdate{
		UpdateOf: rollDices,
		PlayerID: match.DiceOwner,
		Points: match.Players[diceOwnerIdx].Points,
		DicesInfo: rolledDices.DicesInfo,
		UpdateVer: match.UpdateVer,
	}

	if allHorsesOnBoard {
		next = nextAction{
			PlayerID: match.MoveOwner,
			Action: chooseHorsesToWalk,
		}
	} else {
		next = nextAction{
			PlayerID: match.MoveOwner,
			Action: placeHorses,
		}
	}

	return handlePayload{
		Update: update,
		Next: next,
	}
}

/* Handle Fa Cai
   Update Logic:
   * check dices N => decrement dice owner's points by two.
   * set the move owner to the next player and move times to 1

   Next Action:
   check move owner's all horses on board => 
   * true => choose horses to walk
   * false => place horses
*/
func handleFaCai(diceOwnerIdx int, rolledDices rolledDices, match *models.GameState) (handlePayload) {
	var update rollDicesUpdate
	var next nextAction

	/* decrement current player's points by 2 */
	match.Players[diceOwnerIdx].Points += rolledDices.N

	nextPlayerIdx := (match.Round + 1) % len(match.Players)

	/* set move owner and move times */
	match.MoveOwner = match.Players[nextPlayerIdx].PlayerID
	match.MoveMotive = faCaiByLast
	match.MoveTimes = 1
	match.MoveHorsesNum = 2
	match.MoveSteps = rolledDices.M

	nextPlayerAllHorsesOnBoard := checkAllHorsesOnBoard(match.Players[nextPlayerIdx].HorsePieces)

	match.UpdateVer++
	update = rollDicesUpdate{
		UpdateOf: rollDices,
		PlayerID: match.DiceOwner,
		Points: match.Players[diceOwnerIdx].Points,
		DicesInfo: rolledDices.DicesInfo,
		UpdateVer: match.UpdateVer,
	}

	if nextPlayerAllHorsesOnBoard {
		next = nextAction{
			PlayerID: match.MoveOwner,
			Action: chooseHorsesToWalk,
		}
	} else {
		next = nextAction{
			PlayerID: match.MoveOwner,
			Action: placeHorses,
		}
	}

	return handlePayload{Update: update, Next: next}
}

/* Handle San Cai
   Update Logic:
   * first san cai and it's not others' true dice or side dice, then it becomes dice owner's true dice. 
     => (use if side dice is already set to determine if true dice is just set)
   * other's true or side dice => decrement dice owner's points by three or two, increment that player's points by three or two
     => set move owner to that player and move times to 1
   * true hit or side hit => decrement dice owner's points by three or two
     => set move owner to the last player and move times to 1
	 => set dice times to 1
	 => can only rethrow three times, 
	    the third time will double the punishment, 
		and set the move owner to dice owner
   **priority: Others' TrueSideDice > TrueSideHit

   Next Action:
   check move owner's all horses on board => 
   * true => choose horses to walk
   * false => place horses
*/
func handleSanCai(diceOwnerIdx int, rolledDices rolledDices, match *models.GameState) (handlePayload) {
	var update any
	var next nextAction
	var moveOwnerIdx int

	/* check if diceOwner has true or side dice */
	diceOwnerHasTOS := diceOwnerHasTrueOrSide(diceOwnerIdx, match)

	/* check if rolled dices is diceOwner's true or side dice */
	isDiceOwnerTOS, diceOwnerTOS := isDiceOwnerTrueOrSide(diceOwnerIdx, rolledDices, match)

	/* check if rolled dices is others' true or side dice */
	isOthersTOS, otherTOS, otherPlayerTOSIdx := isOtherPlayersTrueOrSide(diceOwnerIdx, rolledDices, match)

	/* check if rolled dices is true or side hit */
	isHit, hitType := isTrueOrSideHit(rolledDices.Dices, match)


	if !diceOwnerHasTOS {
		match.Players[diceOwnerIdx].DiceM = rolledDices.M
		match.Players[diceOwnerIdx].TrueDice = rolledDices.Dices
		match.Players[diceOwnerIdx].SideDice = TrueSideDices[rolledDices.Dices]
	}

	match.UpdateVer++

	if isDiceOwnerTOS {
		/* priority 1: dice owner's TrueSideDice */
		moveOwnerIdx = diceOwnerIdx
		match.MoveOwner = match.DiceOwner 
		match.MoveTimes = 2
		match.MoveHorsesNum = 3
		match.MoveSteps = rolledDices.M

		if diceOwnerTOS == "true" {
			match.MoveMotive = trueDiceBySelf
			match.Players[diceOwnerIdx].Points += 3
		} else {
			match.MoveMotive = sideDiceBySelf
			match.Players[diceOwnerIdx].Points += 2
		}

		update = rollDicesUpdate{
			UpdateOf: rollDices,
			PlayerID: match.DiceOwner,
			Points: match.Players[diceOwnerIdx].Points,
			DicesInfo: rolledDices.DicesInfo,
			UpdateVer: match.UpdateVer,
		}
	} else if isOthersTOS {
		/* priority 2: other's TrueSideDice */
		moveOwnerIdx = otherPlayerTOSIdx
		match.MoveOwner = match.Players[otherPlayerTOSIdx].PlayerID
		match.MoveTimes = 1
		match.MoveHorsesNum = 3
		match.MoveSteps = rolledDices.M

		if otherTOS == "true" {
			match.MoveMotive = trueDiceByOther
			match.Players[diceOwnerIdx].Points -= 3
			match.Players[otherPlayerTOSIdx].Points += 3 
		} else if otherTOS == "side" {
			match.MoveMotive = sideDiceByOther
			match.Players[diceOwnerIdx].Points -= 2
			match.Players[otherPlayerTOSIdx].Points += 2
		}

		update = rollDicesTwoPlayersUpdate {
			UpdateOf: rollDicesTwoPlayers,
			PlayerOneID: match.Players[diceOwnerIdx].PlayerID,
			PointsOne: match.Players[diceOwnerIdx].Points,
			PlayerTwoID: match.Players[otherPlayerTOSIdx].PlayerID,
			PointsTwo: match.Players[otherPlayerTOSIdx].Points,
			DicesInfo: rolledDices.DicesInfo,
			UpdateVer: match.UpdateVer,
		}
	} else if isHit {
		/* priority 3: is true or side hit */
		if match.TrueSideHits < 2 {
			lastPlayerIdx := (match.Round - 1) % len(match.Players)

			/* set move owner to the last player and move times to 1 */
			moveOwnerIdx = lastPlayerIdx
			match.MoveOwner = match.Players[lastPlayerIdx].PlayerID
			match.MoveTimes = 1
			match.MoveHorsesNum = 2
			match.MoveSteps = rolledDices.M

			/* dice owner remain the same, and get another chance for rolling dices after last player's move */
			match.DiceTimes = 1
			/* increment TrueSideHits by 1 */
			match.TrueSideHits++

			/* decrement dice owner's points by 3 or 2 */
			if hitType == "true" {
				match.MoveMotive = trueHitByNext
				match.Players[diceOwnerIdx].Points -= 3
			} else if hitType == "side" {
				match.MoveMotive = sideHitByNext
				match.Players[diceOwnerIdx].Points -= 2
			}

		} else {
			/* set move owner to dice owner because TrueSideHits happens 3 times */
			moveOwnerIdx = diceOwnerIdx
			match.MoveOwner = match.DiceOwner
			match.MoveMotive = normalMove
			match.MoveTimes = 1
			match.MoveHorsesNum = 1
			match.MoveSteps = rolledDices.M

			match.TrueSideHits = 0

			/* decrement dice owner's points by 6 or 4 */
			if hitType == "true" {
				match.Players[diceOwnerIdx].Points -= 6
			} else if hitType == "side" {
				match.Players[diceOwnerIdx].Points -= 4
			}
		}

		update = rollDicesUpdate{
			UpdateOf: rollDices,
			PlayerID: match.DiceOwner,
			Points: match.Players[diceOwnerIdx].Points,
			DicesInfo: rolledDices.DicesInfo,
			UpdateVer: match.UpdateVer,
		}
	} else {
		/* the action for diceOwner first setting their own true dice and side dice */
		/* or other san cai */
		moveOwnerIdx = diceOwnerIdx
		match.MoveOwner = match.DiceOwner
		match.MoveMotive = normalMove
		match.MoveTimes = 1
		match.MoveHorsesNum = 1
		match.MoveSteps = rolledDices.M

		update = rollDicesUpdate {
			UpdateOf: rollDices,
			PlayerID: match.DiceOwner,
			Points: match.Players[diceOwnerIdx].Points,
			DicesInfo: rolledDices.DicesInfo,
			UpdateVer: match.UpdateVer,
		}
	}
	

	moveOwnerAllHorsesOnBoard := checkAllHorsesOnBoard(match.Players[moveOwnerIdx].HorsePieces)

	if moveOwnerAllHorsesOnBoard {
		next = nextAction{
			PlayerID: match.MoveOwner,
			Action: chooseHorsesToWalk,
		}
	} else {
		next = nextAction{
			PlayerID: match.MoveOwner,
			Action: placeHorses,
		}
	}

	return handlePayload{Update: update, Next: next}
}

/* ----- End: Handlers for Three Types of Cai ----- */


/* ----- Helper Functions for Handlers for Three Types of Cai ----- */
func getRolledDicesInfo(payload json.RawMessage) (rolledDices, error) {
	var dices [3]int
	err := json.Unmarshal(payload, &dices)
	
	if err != nil {
		return rolledDices{}, errors.New("Invalid payload data")
	}

	dicesInfo, _ := DicesInfoMap[dices]

	return rolledDices{Dices: dices, DicesInfo: dicesInfo}, nil
}


func isOtherPlayersTrueOrSide(diceOwnerIdx int, rolledDices rolledDices, match *models.GameState) (bool, string, int) {
	for i, p := range match.Players {
		if i == diceOwnerIdx {
			continue
		}
		if p.DiceM != 0 && rolledDices.M == p.DiceM {
			if rolledDices.Dices == p.TrueDice {
				return true, "true", i
			} else {
				return true, "side", i
			}
		}
	}
	return false, "", -1
}

func isDiceOwnerTrueOrSide(diceOwnerIdx int, rolledDices rolledDices, match *models.GameState) (bool, string) {
	if rolledDices.M == match.Players[diceOwnerIdx].DiceM {
		if rolledDices.Dices == match.Players[diceOwnerIdx].TrueDice {
			return true, "true"
		} else {
			return true, "side"
		}
	}
	return false, ""
}

func diceOwnerHasTrueOrSide(diceOwnerIdx int, match *models.GameState) bool {
	if match.Players[diceOwnerIdx].DiceM == 0 {
		return false
	}
	return true
}


func isTrueOrSideHit(rolledDices [3]int, match *models.GameState) (bool, string) {
	lastDiceOwnerIdx := (match.Round - 1) % len(match.Players)
	if lastDiceOwnerIdx < 0 {
		return false, ""
	}

	lastDices := match.Players[lastDiceOwnerIdx].LatestDice 

	if rolledDices == lastDices {
		return true, "true"
	}

	for _, sd := range TrueSideDices[lastDices] {
		if rolledDices == sd {
			return true, "side"
		}
	}
	
	return false, ""
}