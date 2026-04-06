package game

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/models"
	"github.com/redis/go-redis/v9"
)

type PlaceHorsesHandler struct{}

/* Place Horses Rules
   1. the starting point is the first cell
   2. when the cell is not accessible, player should finish the rest of steps by turning back
   3. If the cell is accessible and the pieces inside are own pieces, then they can be piled 
      together, and no further steps with an extra DiceTimes.
      If the cell is accessible and the pieces inside are not own pieces, then attack the horses 
	  and occupy the cell, and no further steps with an extra MoveTimes and correspongding reward points
   4. If the final position is the empty nests(excluding 起点, 终点, and 飞龙院) with no other players' 
      horse pieces, get one reward point.
   5. cannot enter or pass nests(excluding 起点, 终点, and 飞龙院) that have other players' horse pieces
*/
func (h *PlaceHorsesHandler) Handle(message models.IncomingMessage, store *redis.Client) (models.GenericUpdateMessage) {
	var payload handlePayload

	var ctx, cancel = context.WithTimeout(context.Background(), time.Second * 30)
	defer cancel()

	/* get game state */
	match, err := getGameState(ctx, message.GameID, store)
	if err == redis.Nil || err != nil {
		return sendError(message.GameID, 1011, err.Error())
	}

	/* check if the player is the move owner */
	if message.PlayerID != match.MoveOwner {
		return sendError(message.GameID, 1011, "Internal Error: game state corruption")
	}

	/* get move owner's index */
	moveOwnerIdx, err := getPlayerIndex(message.PlayerID, &match)

	if err != nil {
		return sendError(message.GameID, 1011, "Internal Error: game state corruption")
	}

	moveOwnerAllHorsesOnBoard := checkAllHorsesOnBoard(match.Players[moveOwnerIdx].HorsePieces)

	/* if move owner's all horses are on the board, then return error */
	if moveOwnerAllHorsesOnBoard {
		return sendError(message.GameID, 1011, "Internal Error: game state corruption")
	}

	/* decrement move times by 1 to indicate that a move has been made */
	match.MoveTimes -= 1

	// UPDATE PART
	/* get the list of horses to place */
	horsesToPlace := getHorsesToPlace(match.MoveHorsesNum, match.Players[moveOwnerIdx].HorsePieces)

	/* place horses and attack horses(if applicable), update state */
	placesHorses, attackedHorses := placeMoveOwnerHorses(moveOwnerIdx, horsesToPlace, &match)

	update := placeHorsesUpdate{
		UpdateOf: placeHorses,
		PlayerID: match.MoveOwner,
		Points: match.Players[moveOwnerIdx].Points,
		PlaceHorses: placesHorses,
		AttackedHorses: attackedHorses,
	}

	// NEXT ACTION PART
	var next nextAction
	if match.MoveTimes <= 0 {
		match.MoveOwner = uuid.Nil
		match.MoveMotive = ""
		match.MoveTimes = 0
		match.MoveHorsesNum = 0
		match.MoveSteps = 0
		if match.DiceTimes <= 0 {
			match.Round += 1
			match.DiceOwner = match.Players[match.Round % len(match.Players)].PlayerID
			match.DiceTimes = 1
			match.TrueSideHits = 0
		}
		next = nextAction{
			PlayerID: match.DiceOwner,
			Action: rollDices,
		}
	} else {
		moveOwnerAllHorsesOnBoard = checkAllHorsesOnBoard(match.Players[moveOwnerIdx].HorsePieces)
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
	}
	
	/* combine update and next action */
	payload.Update = update
	payload.Next = next

	match.UpdatedAt = time.Now()

	err = saveGameState(ctx, message.GameID, match, store)
	if err != nil {
		return sendError(message.GameID, 1011, err.Error())
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return sendError(message.GameID, 1011, err.Error())
	}

	return models.GenericUpdateMessage{
		GameID: message.GameID,
		Type: placeHorsesUpdateType,
		Payload: payloadJSON,
	}

}


/* ----- Helper Functions for Place Horses ----- */
func getHorsesToPlace(moveHorsesNum int, moveOwnerHorsePieces [20]models.HorseState) []int {
	horsesToPlace := make([]int, 0, moveHorsesNum)
	horsesAdded := 0
	for i, hp := range moveOwnerHorsePieces {
		if hp.OnBoard == false {
			horsesToPlace = append(horsesToPlace, i)
			horsesAdded += 1
		}
		if i == len(moveOwnerHorsePieces) - 1 || horsesAdded == moveHorsesNum {
			break
		}
	}
	return horsesToPlace
}


func placeMoveOwnerHorses(moveOwnerIdx int, horsesToPlace []int, match *models.GameState) (moveHorses, attackedHorses) {
	horsesToPlaceNum := len(horsesToPlace)
	attackedPlayer := uuid.Nil
	attackedHorsePieces := make([]int, 0)
	currPos := -1
	cellToEnter := 0
	direction := 1
	/* the logic for handling the steps when placing horses  */
	for i := 0; i < match.MoveSteps; i++ {
		/* handle the two scenarios when cellToEnter is 0 */
		if cellToEnter == 0 {
			if direction == -1 {
				currPos = cellToEnter
				direction = 1
				cellToEnter += direction
			} else {
				currPos = cellToEnter
				cellToEnter += direction
			}
			continue
		}

		if match.Board[cellToEnter].CurrOwner == uuid.Nil {
			/* the cell can be entered if no players occupy it */
			currPos = cellToEnter
			cellToEnter += direction
		} else if match.Board[cellToEnter].CurrOwner == match.Players[moveOwnerIdx].PlayerID {
			/* the cell can be entered if it belongs to the move owner and move owner should stop moving */
			currPos = cellToEnter
			match.MoveTimes += 1 // add extra move times
			break
		} else {
			/* when the cell is occupied by another player */
			if len(match.Board[cellToEnter].HorsePieces) > horsesToPlaceNum || cellToEnter == lxjNest {
				/* the cell cannot be entered if another player's horses are more or it is a nest */
				direction = -direction
				cellToEnter += direction
			} else {
				/* the cell can be entered if another player's horses are fewer and move owner should stop moving */
				attackedPlayer = match.Board[cellToEnter].CurrOwner
				attackedHorsePieces = append(attackedHorsePieces, match.Board[cellToEnter].HorsePieces...)
				currPos = cellToEnter
				match.MoveTimes += 1 // add extra move times
				break
			}
		}
	}

	/* if the final position is the nest, increment move owner's points by 1 */
	if currPos == lxjNest {
		match.Players[moveOwnerIdx].Points += 1
	}

	var attackedHorses attackedHorses

	/* update game state after calculating the final position */

	/* handle attacked horses if any */
	if attackedPlayer != uuid.Nil && len(attackedHorsePieces) > 0 {
		attackedHorses = attackHorses(currPos, attackedPlayer, attackedHorsePieces, match)
		/* update move owner's points */
		if len(attackedHorsePieces) < 20 {
			match.Players[moveOwnerIdx].Points += len(attackedHorsePieces)
		} else {
			match.Players[moveOwnerIdx].Points += 50
		}		
	}

	for _, hpIdx := range horsesToPlace {
		match.Players[moveOwnerIdx].HorsePieces[hpIdx].OnBoard = true
		match.Players[moveOwnerIdx].HorsePieces[hpIdx].Position = currPos
	}

	match.Board[currPos].CurrOwner = match.Players[moveOwnerIdx].PlayerID
	match.Board[currPos].HorsePieces = horsesToPlace

	return moveHorses{
		HorsePieces: horsesToPlace,
		Steps: match.MoveSteps,
		FinalPosition: currPos,
	}, attackedHorses
}


func attackHorses(cellPos int, attackedPlayerID uuid.UUID, attackedHorsePieces []int, match *models.GameState) attackedHorses {
	attackedPlayerIdx := -1
	for i, p := range match.Players {
		if p.PlayerID == attackedPlayerID {
			attackedPlayerIdx = i
			break
		}
	}

	/* update horse state for the attacked horses */
	for _, hpIdx := range attackedHorsePieces {
		match.Players[attackedPlayerIdx].HorsePieces[hpIdx] = models.HorseState{}
	}

	/* update the board state after attack */
	match.Board[cellPos] = models.Cell{}

	return attackedHorses{
		PlayerID: attackedPlayerID,
		HorsePieces: attackedHorsePieces,
	}
}