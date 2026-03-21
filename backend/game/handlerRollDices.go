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

	currPlayerIdx := match.Round % len(match.Players)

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
			Points: dicesInfo.N,
			Dices: dicesInfo,
		}
		next = nextAction{
			PlayerID: playerID,
			Action: chooseHorsesToWalk,
		}
	} else {
		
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


func shangCaiPlaceHorses(match *models.GameState, currPlayerIdx int, dicesInfo DicesInfo) (moveHorses, AttackedHorses) {
	horsesToPlaceNum := dicesInfo.N
	if slices.Contains(match.Players[currPlayerIdx].SideDice, match.CurrDice) {
		horsesToPlaceNum += 2
	}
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

	finalPosition := -1

	for i := 0; i < dicesInfo.M; i++ {
		if match.Board[i].CurrOwner == uuid.Nil {
			finalPosition++
			continue
		}
		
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

