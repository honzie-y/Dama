from typing import Literal
from .state import HorsePiece

class RollCommand():
    type: Literal["roll"]

class MoveCommand():
    type: Literal["move"]
    chosen_pieces: list[HorsePiece]

GameCommand = RollCommand | MoveCommand