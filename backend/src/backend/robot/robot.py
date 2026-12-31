from ..game.state import GameState, Cell
from ..game import command
from typing import Protocol
import random

class Robot(Protocol):
    def decide(self, state: GameState) -> command.GameCommand:
        ...

class RandomRobot:
    def decide(self, state: GameState) -> command.GameCommand:
        if not state.players[state.turn].bot:
            return command.ErrorCommand(message=f"it should be human player's turn(turn={state.turn})")
        turn = state.turn
        match state.requested_command:
            case "roll":
                return command.RollCommand()
            case "update_turn":
                return command.UpdateTurnCommand()
            case "move":
                single_board: list[Cell] = [Cell() for _ in range(91)]
                position_set: set[int] = set()
                for piece in state.players[turn].pieces:
                    if piece.pos == -1:
                        return command.ErrorCommand(message=f"pieces not placed exist, cannot move(turn={state.turn})")
                    if piece.pos != 90:
                        single_board[piece.pos].horses.append(piece)
                        position_set.add(piece.pos)
                
                picked = random.choice(sorted(position_set))
                return command.MoveCommand(chosen_pieces=single_board[picked].horses)
                

