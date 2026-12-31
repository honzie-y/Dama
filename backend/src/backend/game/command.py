from typing import Literal
from .state import HorsePiece
from dataclasses import dataclass

@dataclass(slots=True)
class RollCommand:
    type: Literal["roll"]

@dataclass(slots=True)
class MoveCommand:
    type: Literal["move"]
    chosen_pieces: list[HorsePiece]

@dataclass(slots=True)
class UpdateTurnCommand:
    type: Literal["update_turn"]

@dataclass(slots=True)  
class ErrorCommand:
    type: Literal["error"]
    message: str

GameCommand = RollCommand | MoveCommand | UpdateTurnCommand | ErrorCommand