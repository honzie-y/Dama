package game

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/models"
	"github.com/redis/go-redis/v9"
)

// Check round monitor related fields all the time
// Only need to check if someone wins when there are horses reaching the destination

type RollDiceHandler struct {}

func (h *RollDiceHandler) Handle(message models.IncomingMessage, store *redis.Client) (models.GenericUpdateMessage) {
	var payload handlePayload

	var ctx, cancel = context.WithTimeout(context.Background(), time.Second*60)
	defer cancel()

	match, err := getGameState(ctx, message.GameID, store)

	if err == redis.Nil || err != nil {
		return sendError(message.GameID, 1011, err.Error())
	}

	currPlayerIdx := match.Round % len(match.Players)

	if match.Players[currPlayerIdx].PlayerID != message.PlayerID {
		return sendError(message.GameID, 1011, "Internal Error")
	}

	rolledDices, dicesInfo, err := getRolledDicesInfo(message.Payload)	
	if err != nil {
		return sendError(message.GameID, 1007, err.Error())
	}

	/* Update CurrDice */
	match.CurrDice = rolledDices
	/* Decrement DiceTimes by 1, indicates dices have been thrown */
	match.DiceTimes--
	
	switch dicesInfo.Type {
	case "赏采":
	case "罚采":
	case "散采":
	default:
		return sendError(message.GameID, 1011, "Internal Error")
	}


	return models.GenericUpdateMessage{}
}

/* ----- Handlers for Three Types of Cai ----- */

/*	Handle Shang Cai
	Update Logic:
	check dices N => increment N points of the player
	check HHGC => increment DiceTimes in Game State by 1 if true
	check HorsesAllOnBoard => place horses first if false (check side dices to increment N by 2), check attacked horses
	
	Two Situations for Next Action:
	place horses => check left DiceTimes => if DiceTimes > 0, DiceOwner and Round remain unchanged, next action is the Same Player Roll Dices
	no place horses => next action is Choose Horses to Walk
*/
func handleShangCai(playerID uuid.UUID, match *models.GameState, dicesInfo DicesInfo) (handlePayload, error) {
	var update any
	var next nextAction

	

	/* Increment Points of the Player */
	match.Players[currPlayerIdx].Points += dicesInfo.N

	/* Increment DiceTimes by 1 If ShangCai is HHGC */
	if dicesInfo.HHGC {
		match.DiceTimes++
	}

	/* Check if all the horse pieces are on the board */
	allHorsesOnBoard := checkAllHorsesOnBoard(match.Players[currPlayerIdx].HorsePieces)

	if allHorsesOnBoard {
		update = rollDicesUpdate{
			PlayerID: playerID,
			UpdateOf: rollDices,
			Points: match.Players[currPlayerIdx].Points,
			Dices: dicesInfo,
		}
		next = nextAction{
			PlayerID: playerID,
			Action: chooseHorsesToWalk,
		}
	} else {
		mh, ah := shangCaiPlaceHorses(match, currPlayerIdx, dicesInfo)
		update = rollDicesPlaceHorsesUpdate{
			PlayerID: playerID,
		}
	}
	
	


	


	
	

	

	return handlePayload{}, nil
}

/* ----- End: Handlers for Three Types of Cai ----- */


/* ----- Helper Functions for Handlers for Three Types of Cai ----- */
func checkAllHorsesOnBoard(horsePieces [20]models.HorseState) bool {
	horsesAllOnBoard := true
	for _, hp := range horsePieces {
		if hp.OnBoard == false {
			horsesAllOnBoard = false
			break
		}
	}
	return horsesAllOnBoard
}

/* Place Horses Rules
   1. the starting point is the first cell
   2. when the cell is not accessible, player should finish the left steps by turning back
   3. If the cell is accessible and the pieces inside are own pieces, then they can be piled 
      together, and no further steps with an extra DiceTimes.
      If the cell is accessible and the pieces inside are not own pieces, then attack the horses 
	  and occupy the cell, and no further steps with an extra DiceTimes and correspongding reward points
   4. If the final position is the empty nests(excluding 起点, 终点, and 飞龙院) with no other players' 
      horse pieces, get one reward point.
   5. cannot enter or pass nests(excluding 起点, 终点, and 飞龙院) that have other players' horse pieces
*/
func shangCaiPlaceHorses(match *models.GameState, currPlayerIdx int, dicesInfo DicesInfo) (moveHorses, AttackedHorses) {
	var mh moveHorses
	var ah AttackedHorses

	/* compute the amount of horse pieces to place */
	horsesToPlaceNum := dicesInfo.N
	if slices.Contains(match.Players[currPlayerIdx].SideDice, match.CurrDice) {
		horsesToPlaceNum += 2
	}

	/* find the exact horse pieces to place (<= horsesToPlaceNum) */
	horsesToPlace := make([]int, 0, horsesToPlaceNum)
	horsesAdded := 0
	for i, hp := range match.Players[currPlayerIdx].HorsePieces {
		if !hp.OnBoard && horsesAdded < horsesToPlaceNum {
			horsesToPlace = append(horsesToPlace, i)
			horsesAdded++
		}
		if horsesAdded == horsesToPlaceNum {
			break
		}
	}

	/* compute the final position of placed horse pieces */
	finalPosition := -1
	pte := 0 // Position To Enter
	direction := 1
	for i := 0; i < dicesInfo.M; i++ {
		if match.Board[pte].CurrOwner == uuid.Nil || len(match.Board[pte].HorsePieces) == 0 {
			finalPosition = pte
			pte += direction
			if pte == -1 && direction == -1{
				pte = 1
				direction = -direction
			}
		} else {
			if match.Board[pte].CurrOwner == match.Players[currPlayerIdx].PlayerID {
				finalPosition = pte
				match.DiceTimes++
				break
			} else {
				/* check if is a nest that has owner now */
				if _, ok := nests[pte]; ok {
					direction = -direction
					pte += direction
					continue
				}
				if len(match.Board[pte].HorsePieces) > len(horsesToPlace) {
					direction = -direction
					pte += direction
				} else {
					finalPosition = pte
					ah = attackHorses(finalPosition, match.Board[finalPosition].CurrOwner, match.Board[finalPosition].HorsePieces, match)
					if len(ah.HorsePieces) >= 20 {
						match.Players[currPlayerIdx].Points += 50
					} else {
						match.Players[currPlayerIdx].Points += len(ah.HorsePieces)
					}
					match.DiceTimes++
					break
				}
			}
		}
	}

	/* update the information for the player's horse pieces */
	for _, hpIdx := range horsesToPlace {
		match.Players[currPlayerIdx].HorsePieces[hpIdx].OnBoard = true
		match.Players[currPlayerIdx].HorsePieces[hpIdx].Position = finalPosition
	}
	mh = moveHorses{
		PlayerID: match.Players[currPlayerIdx].PlayerID,
		HorsePieces: horsesToPlace,
		Steps: dicesInfo.M,
		FinalPosition: finalPosition,
	}

	/* update Board Cell at finalPosition, if the starting cell has no owners */
	if finalPosition != 0 {
		match.Board[finalPosition].CurrOwner = match.Players[currPlayerIdx].PlayerID
		match.Board[finalPosition].HorsePieces = horsesToPlace
	}
	

	/* update Points if finalPosition is a nest */
	if _, ok := nests[finalPosition]; ok {
		match.Players[currPlayerIdx].Points++
	}

	return mh, ah
}

/* potential errors:
   1. player does not existed
*/
func attackHorses(cellPos int, attackedPlayerID uuid.UUID, attackedHorsePieces []int, match *models.GameState) AttackedHorses {
	playerIdx := -1
	for i, p := range match.Players {
		if p.PlayerID == attackedPlayerID {
			playerIdx = i
			break
		}
	}
	
	for _, hpIdx := range attackedHorsePieces {
		match.Players[playerIdx].HorsePieces[hpIdx] = models.HorseState{}
	}

	match.Board[cellPos] = models.Cell{}

	return AttackedHorses{
		PlayerID: attackedPlayerID,
		HorsePieces: attackedHorsePieces,
	}
}


func getRolledDicesInfo(payload json.RawMessage) ([3]int, DicesInfo, error) {
	var rolledDices [3]int
	err := json.Unmarshal(payload, &rolledDices)
	
	if err != nil {
		return [3]int{}, DicesInfo{}, errors.New("Invalid payload data")
	}

	dicesInfo, _ := DicesInfoMap[rolledDices]

	return rolledDices, dicesInfo, nil
}

