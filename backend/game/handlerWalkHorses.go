package game

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/honzie-y/horse-coin/backend/models"
	"github.com/redis/go-redis/v9"
)

type WalkHorsesHandler struct {}

/* Walk Horses Rules
   1. when the cell is not accessible, player should finish the rest of steps by turning back
   2. If the cell is accessible and the pieces inside are own pieces, then they can be piled 
      together, and no further steps with an extra DiceTimes.
      If the cell is accessible and the pieces inside are not own pieces, then attack the horses 
	  and occupy the cell, and no further steps with an extra MoveTimes and correspongding reward points
   3. If the final position is the empty nests(excluding 起点, 终点, and 飞龙院) with no other players' 
      horse pieces, get one reward point.
   4. cannot enter or pass nests(excluding 起点, 终点, and 飞龙院) that have other players' horse pieces

   rules for special cells:
   1. 函谷关
      the first player to enter or pass 函谷关 has to pile more than 10 horses to enter or pass it. They
	  can get 50 points for it. The following players can enter or pass it without piling horses.
	  after 函谷关, players cannot pass cells with more than 1 horses of other players.
   2. 飞龙院
      with all 20 horses piled together and gui cai dice or true dice(or other player throw the current 
	  player's true dice), the player can pass 飞龙院.
   3. 夹
      the player can only pass 夹 when jia cai dice is rolled. The steps to walk is (M - the point of the same dices * 2).
   4. 堑
      players can enter 堑 with other players in it, but cannot attack other players.
	  ① current players roll gui cai dice ② current players roll true dice; ③ other players roll the 
	  current player's true dice; ④ the last player rolls fa cai; ⑤ the next player rolls true hit 
	  ⑥ the next player rolls side hit. Only when one of these six scenarios happens, the current player
	  can leave 堑, put N horses to the destination cell, and get N points.

   rewards for reaching destination:
   200 points - leaving 夹 and walk 6 steps to reach destination
   100 points - other scenarios to reach destination
*/

func (h *WalkHorsesHandler) Handle(message models.IncomingMessage, store *redis.Client) (models.GenericUpdateMessage) {
	var payload handlePayload

	var ctx, cancel = context.WithTimeout(context.Background(), time.Second * 30)
	defer cancel()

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

	/* get dice owner's index */
	diceOwnerIdx, err := getPlayerIndex(match.DiceOwner, &match)
	if err != nil {
		return sendError(message.GameID, 1011, "Internal Error: game state corruption")
	}

	/* check if move owner's horses are all on the board */
	moveOwnerAllHorsesOnBoard := checkAllHorsesOnBoard(match.Players[moveOwnerIdx].HorsePieces)
	if !moveOwnerAllHorsesOnBoard {
		return sendError(message.GameID, 1011, "Internal Error: game state corruption")
	}

	/* decrement move times by 1 to indicate that a move has been made */
	match.MoveTimes -= 1

	/* get chosen horses to walk from incoming payload */
	chosenHorses, err := getChosenHorsesToWalk(message.Payload)
	if err != nil {
		return sendError(message.GameID, 1011, err.Error())
	}

	/* check if chosen horses are valid */
	if !checkChosenHorsesValid(moveOwnerIdx, chosenHorses, &match) {
		return sendError(message.GameID, 1011, "Internal Error: game state corruption")
	}

	/* get the starting position of move owner's chosen horses */
	moveOwnerHorsesStartPos := match.Players[moveOwnerIdx].HorsePieces[chosenHorses.HorsePieces[0]].Position

	// UPDATE PART
	/* walk horses, attack horses(if applicable), update state */
	moveHorses, attackedHorses := walkMoveOwnerHorses(moveOwnerIdx, diceOwnerIdx, chosenHorses.HorsePieces, &match)

	/* check if move owner has reached the destination */
	moveOwnerWins := doesMoveOwnerWin(moveOwnerIdx, &match)

	if moveOwnerWins {
		match.Status = "finished"
		match.Winner = match.MoveOwner
		/* check if the starting position is the frist 夹 */
		if moveOwnerHorsesStartPos == 84 {
			match.Players[moveOwnerIdx].Points += 200
		} else {
			match.Players[moveOwnerIdx].Points += 100
		}
	}

	update := walkHorsesUpdate{
		UpdateOf: chooseHorsesToWalk,
		PlayerID: match.MoveOwner,
		Points: match.Players[moveOwnerIdx].Points,
		WalkHorses: moveHorses,
		AttackedHorses: attackedHorses,
	}

	// NEXT ACTION PART
	var next any
	if moveOwnerWins {
		playersFinalCoins := calculatePlayersFinalCoins(&match)
		next = winAction{
			PlayersFinalCoins: playersFinalCoins,
			Action: win,
		}
	} else {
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
			next = nextAction {
				PlayerID: match.MoveOwner,
				Action: chooseHorsesToWalk,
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

	if moveOwnerWins {
		return models.GenericUpdateMessage{
			GameID: message.GameID,
			Type: hasWinnerUpdateType,
			Payload: payloadJSON,
		}
	}

	return models.GenericUpdateMessage{
		GameID: message.GameID,
		Type: walkHorsesUpdateType,
		Payload: payloadJSON,
	}
}

/* ----- Core Function for Walking Horses ----- */
func walkMoveOwnerHorses(moveOwnerIdx, diceOwnerIdx int, chosenHorses []int, match *models.GameState) (moveHorses, attackedHorses) {
	currPos := match.Players[moveOwnerIdx].HorsePieces[chosenHorses[0]].Position
	cellToEnter := currPos + 1
	direction := 1
	chosenHorsesNum := len(chosenHorses)
	moveSteps := match.MoveSteps
	attackedPlayer := uuid.Nil
	attackedHorsePieces := make([]int, 0)

	if currPos <= 88 && currPos >= 84 {
		/* when the current position is within 夹 */
		isJiaCai, jiaCaiSteps := isLatestDiceJiaCai(diceOwnerIdx, match)
		if !isJiaCai {
			return moveHorses{}, attackedHorses{}
		}
		moveSteps = jiaCaiSteps
	}

	if currPos == 89 {
		/* only when one of the six scenarios is met, move owner's horses are allowed to leave 堑 */
		if match.MoveMotive == normalMove || match.MoveMotive == sideDiceByOther || match.MoveMotive == sideDiceBySelf {
			return moveHorses{}, attackedHorses{}
		}
		match.Players[moveOwnerIdx].Points += match.MoveHorsesNum
		horsesNumToReachDest := min(chosenHorsesNum, match.MoveHorsesNum)
		for i := 0; i < horsesNumToReachDest; i++ {
			match.Players[moveOwnerIdx].HorsePieces[chosenHorses[i]].Position = 90
			match.Players[moveOwnerIdx].HorsePieces[chosenHorses[i]].ReachedDest = true
		}
		return moveHorses{
			HorsePieces: chosenHorses[:horsesNumToReachDest],
			Steps: 1,
			FinalPosition: 90,
		}, attackedHorses{}
	}

	for i := 0; i < moveSteps; i++ {
		if cellToEnter == 0 && direction == -1{
			currPos = cellToEnter
			direction = 1
			cellToEnter += direction
			continue
		}

		if cellToEnter == 90 && direction == 1{
			currPos = cellToEnter
			direction = -1
			cellToEnter += direction
			continue
		}

		if match.Board[cellToEnter].CurrOwner == uuid.Nil {
			if cellToEnter == flyNest {
				/* when the next cell is 飞龙院 */
				if chosenHorsesNum == 20 && (match.MoveMotive == guiCaiBySelf || match.MoveMotive == trueDiceBySelf || match.MoveMotive == trueDiceByOther) {
					currPos = cellToEnter
					cellToEnter += direction
				} else {
					direction = -direction
					cellToEnter += direction
				}
			} else if cellToEnter == hggNest {
				/* when the next cell is 函谷关 */
				if match.HGGFirstPasser == uuid.Nil {
					if chosenHorsesNum >= 10 {
						currPos = cellToEnter
						cellToEnter += direction
						match.HGGFirstPasser = match.Players[moveOwnerIdx].PlayerID
						match.Players[moveOwnerIdx].Points += 50
					} else {
						direction = -direction
						cellToEnter += direction
					}
				} else {
					currPos = cellToEnter
					cellToEnter += direction
				}
			} else {
				/* when the next cell is empty and not a special cell */
				currPos = cellToEnter
				cellToEnter += direction
			}
		} else if match.Board[cellToEnter].CurrOwner == match.Players[moveOwnerIdx].PlayerID {
			/* when the next cell is occupied by own pieces, pile horses together and stop moving */
			currPos = cellToEnter
			match.MoveTimes += 1
			break
		} else {
			/* when the next cell is occupied by another player's horses */
			if cellToEnter > hggNest {
				/* when the horses have passed 函谷关 */
				if len(match.Board[cellToEnter].HorsePieces) >= 2 || cellToEnter == tpsNest || cellToEnter == tsjNest || cellToEnter == qjyNest || cellToEnter == flyNest{
					/* when the next cell is occupied by more than 2 horses of another player, cannot enter and turn back */
					direction = -direction
					cellToEnter += direction
				} else {
					/* when the next cell is occupied by 1 horse of another player, attack and occupy the cell, and stop moving */
					attackedPlayer = match.Board[cellToEnter].CurrOwner
					attackedHorsePieces = append(attackedHorsePieces, match.Board[cellToEnter].HorsePieces...)
					currPos = cellToEnter
					match.MoveTimes += 1
					break
				}
			} else {
				/* when the horses do not pass 函谷关 */
				if len(match.Board[cellToEnter].HorsePieces) > chosenHorsesNum || cellToEnter == lxjNest || cellToEnter == ymgNest || cellToEnter == qyjNest || cellToEnter == syjNest || cellToEnter == hggNest {
					/* when the next cell is occupied by more horses of another player or it is a nest, cannot enter and turn back */
					direction = -direction
					cellToEnter += direction
				} else {
					/* when the next cell is occupied by fewer horses of another player, attack and occupy the cell, and stop moving */	
					attackedPlayer = match.Board[cellToEnter].CurrOwner
					attackedHorsePieces = append(attackedHorsePieces, match.Board[cellToEnter].HorsePieces...)
					currPos = cellToEnter
					match.MoveTimes += 1
					break
				}
			}
		}
	}

	if currPos >= 9 && currPos < 81 && currPos % 9 == 0 {
		/* when the final position is an empty nest, get 1 point */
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

	/* update move owner's horses */
	for _, hpIdx := range chosenHorses {
		match.Players[moveOwnerIdx].HorsePieces[hpIdx].Position = currPos
		if currPos == 90 {
			match.Players[moveOwnerIdx].HorsePieces[hpIdx].ReachedDest = true
		}
	}

	if currPos != 0 && currPos != 90 && currPos != 89 {
		/* update board state if the final position is not 起点, 终点, or 堑 */
		match.Board[currPos].CurrOwner = match.Players[moveOwnerIdx].PlayerID
		match.Board[currPos].HorsePieces = chosenHorses
	}

	return moveHorses{
		HorsePieces: chosenHorses,
		Steps: moveSteps,
		FinalPosition: currPos,
	}, attackedHorses
}


/* ----- Helper Functions For Walk Horses ----- */
func getChosenHorsesToWalk(payload json.RawMessage) (chosenHorsesToWalk, error) {
	var chosenHorses chosenHorsesToWalk
	err := json.Unmarshal(payload, &chosenHorses)
	return chosenHorses, err
}

func checkChosenHorsesValid(moveOwnerIdx int, chosenHorses chosenHorsesToWalk, match *models.GameState) bool {
	pos := match.Players[moveOwnerIdx].HorsePieces[chosenHorses.HorsePieces[0]].Position
	for _, hpIdx := range chosenHorses.HorsePieces {
		if hpIdx < 0 || hpIdx >= 20 {
			return false
		}
		if match.Players[moveOwnerIdx].HorsePieces[hpIdx].OnBoard == false || 
		match.Players[moveOwnerIdx].HorsePieces[hpIdx].ReachedDest == true {
			return false
		}
		if match.Players[moveOwnerIdx].HorsePieces[hpIdx].Position != pos {
			return false
		}
	}
	return true
}

func isLatestDiceJiaCai(diceOwnerIdx int,match *models.GameState) (bool, int) {
	latestDice := match.Players[diceOwnerIdx].LatestDice
	latestDiceInfo, _ := DicesInfoMap[latestDice]
	return latestDiceInfo.JiaCai, latestDiceInfo.JiaCaiSteps
}


func doesMoveOwnerWin(moveOwnerIdx int, match *models.GameState) bool {
	for _, hp := range match.Players[moveOwnerIdx].HorsePieces {
		if hp.ReachedDest == false {
			return false
		}
	}
	return true
}


/* the rule for distributing the coins
   the player with the lowest point will be the baseline and get 0 coins.
   other players's point will be re-calculate based on this baseline.
*/
func calculatePlayersFinalCoins(match *models.GameState) []models.FinalCoins {
	minPoint := match.Players[0].Points
	maxPoint := match.Players[0].Points
	maxPointPlayerIdx := 0
	totalPoints := 0
	playersNum := len(match.Players)
	for i, player := range match.Players {
		if player.Points < minPoint {
			minPoint = player.Points
		}
		if player.Points > maxPoint {
			maxPointPlayerIdx = i
		}
		totalPoints += player.Points
	}

	/* recaculate the total points */
	totalPoints -= playersNum * minPoint
	
	playersFinalCoins := make([]models.FinalCoins, 0, playersNum)
	distributedCoins := 0
	
	for _, player := range match.Players {
		var gainedCoins int = (player.Points - minPoint) / totalPoints * match.TotalCoins
		playersFinalCoins = append(playersFinalCoins, models.FinalCoins{
			PlayerID: player.PlayerID,
			Coins: gainedCoins,
		})
		distributedCoins += gainedCoins
	}

	/* add the left coins to the player with max point */
	leftCoins := match.TotalCoins - distributedCoins
	playersFinalCoins[maxPointPlayerIdx].Coins += leftCoins

	match.FinalCoins = playersFinalCoins
	return playersFinalCoins
}
