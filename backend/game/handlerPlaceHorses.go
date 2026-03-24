package game

import (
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
	  and occupy the cell, and no further steps with an extra DiceTimes and correspongding reward points
   4. If the final position is the empty nests(excluding 起点, 终点, and 飞龙院) with no other players' 
      horse pieces, get one reward point.
   5. cannot enter or pass nests(excluding 起点, 终点, and 飞龙院) that have other players' horse pieces
*/
func (h *PlaceHorsesHandler) Handle(message models.IncomingMessage, store *redis.Client) (models.GenericUpdateMessage) {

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