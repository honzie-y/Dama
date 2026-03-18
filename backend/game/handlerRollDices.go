package game

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/models"
	"github.com/redis/go-redis/v9"
)

// Check round monitor related fields all the time

type RollDiceHandler struct {}

func (h *RollDiceHandler) Handle(message models.IncomingMessage, store *redis.Client) (models.GenericUpdateMessage) {
	var payload handlePayload

	rolledDices, dicesInfo, err := getRolledDicesInfo(message.Payload)

	if err != nil {
		return sendError(message.GameID, 1007, err.Error())
	}

	var ctx, cancel = context.WithTimeout(context.Background(), time.Second*60)
	defer cancel()

	// Indicates the dices have been thrown
	_, err = store.HIncrBy(ctx, gameKey(message.GameID), "dice_times", -1).Result()
	if err != nil {
		return sendError(message.GameID, 1011, "Internal Error")
	}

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
	check HorsesAllOnBoard => place horses first if true (check side dices to increment N by 2), check attacked horses
	
	Two Situations for Next Action:
	place horses => check left DiceTimes => if DiceTimes > 0, DiceOwner and Round remain unchanged, next action is Roll Dices
	no place horses => next action is Choose Horses to Walk
*/
func handleShangCai(ctx context.Context,gameID uuid.UUID, playerID uuid.UUID, dices Dices, dicesInfo DicesInfo, store *redis.Client) (handlePayload, error) {
	var update any
	var next nextAction

	allHorsesOnBoard, err := checkAllHorsesOnBoard(ctx, gameID, playerID, store)

	if err != nil {
		return handlePayload{}, err
	}

	err = updateDiceTimesHHGC(ctx, dicesInfo.HHGC, gameID, playerID, store)

	if err != nil {
		return handlePayload{}, err
	}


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
func checkAllHorsesOnBoard(ctx context.Context, gameID uuid.UUID, playerID uuid.UUID, store *redis.Client) (bool, error) {
	horsesPiecesString, err := store.HGet(ctx, playerKey(gameID, playerID), "horse_pieces").Result()

	if err != nil {
		return false, err
	}

	var horsePieces []models.HorseState
	err = json.Unmarshal([]byte(horsesPiecesString), &horsePieces)
	
	if err != nil {
		return false, err
	}
	
	var horsesAllOnBoard bool = true
	for _, hp := range horsePieces {
		if hp.OnBoard == false {
			horsesAllOnBoard = false
			break
		}
	}

	return horsesAllOnBoard, nil
}

func updateDiceTimesHHGC(ctx context.Context, hhgc bool, gameID uuid.UUID, playerID uuid.UUID, store *redis.Client) (error) {
	if !hhgc {
		return nil
	}

	_, err := store.HIncrBy(ctx, gameKey(gameID), "dice_times", 1).Result()

	if err != nil {
		return err
	}

	return nil
}


func getRolledDicesInfo(payload json.RawMessage) (Dices, DicesInfo, error) {
	var rolledDices Dices
	err := json.Unmarshal(payload, &rolledDices)
	
	if err != nil {
		return [3]int{}, DicesInfo{}, errors.New("Invalid payload data")
	}

	dicesInfo, _ := DicesInfoMap[rolledDices]

	return rolledDices, dicesInfo, nil
}

