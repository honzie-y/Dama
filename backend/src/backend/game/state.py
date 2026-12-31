from dataclasses import dataclass, field, InitVar

@dataclass(slots=True)
class PlayerState:
    id: int
    bot: bool = True
    scores: int = 0
    pieces: list[HorsePiece] = field(init=False)
    zhenbencai: tuple[int, int, int] | None = field(default=None)
    ltst_zhicai: tuple[int, int, int] | None = field(default=None)

    def __post_init__(self):
        if self.id == 0:
            self.bot = False
        else:
            self.bot = True

        self.pieces = [HorsePiece(id=i, texture=self.id, owner=self.id) for i in range(20)]

@dataclass(slots=True)
class HorsePiece:
    id: int
    owner: int
    texture: int
    pos: int = -1

    def __post_init__(self):
        if not 0 <= self.texture <= 4:
            raise ValueError("invalid texture")

@dataclass(slots=True)
class Cell:
    horses: list[HorsePiece] = field(default_factory=list[HorsePiece])

@dataclass(slots=True)
class TurnEle:
    reason: str
    player: int
    zhuang_times: int | None = field(default=None)

@dataclass(slots=True)
class RolledCai:
    player: int
    cai: tuple[int, int, int] | None

@dataclass(slots=True)
class GameState:
    amount: InitVar[int]
    players: list[PlayerState] = field(init=False)
    turn: int = field(default=0)
    normal_turn: int = field(default=0)
    turn_stack: list[TurnEle] = field(default_factory=list[TurnEle])
    requested_command: str = field(default="roll")
    board: list[Cell] = field(default_factory=lambda: [Cell() for _ in range(91)])
    cai_anlys: CaiAnlys | None = field(init=False, default=None)
    hgg_conquered: bool = field(default=False)
    winner: int | None = field(init=False, default=None)

    def __post_init__(self, amount: int):
        if not 0 < amount <= 5:
            raise ValueError("invalid player amount")
        self.players = [PlayerState(id=i) for i in range(amount)]
        self.players[0].bot = False

@dataclass(slots=True)
class ActOption:
    actor: int
    type: str
    pieces_num: int | None = field(default=None)
    steps: int

@dataclass(slots=True)
class ScoreUpdate:
    player: int
    score_change: int

@dataclass(slots=True)
class CaiAnlys:
    cai: tuple[int, int, int]
    cai_type: str
    turn: int
    score_update: list[ScoreUpdate] | None = field(default=None)
    action: ActOption

@dataclass(slots=True)
class ChosenHorse:
    actor: int
    pieces: list[HorsePiece] | None = field(default=None)

@dataclass(slots=True)
class MovedPieces:
    player: int
    pieces: list[HorsePiece]

@dataclass(slots=True)
class ActionResult:
    score_update: list[ScoreUpdate] = field(default_factory=list[ScoreUpdate])
    moved_pieces: list[MovedPieces] = field(default_factory=list[MovedPieces])
    winner: int | None = field(default=None)

@dataclass(slots=True)
class Cai:
    type: str
    name: str
    caishu: int
    n: int = 0

@dataclass(slots=True)
class ErrorMessage:
    code: str
    message: str

@dataclass(slots=True)
class GameUpdate:
    turn: int | None = None
    normal_turn: int | None = None
    turn_stack: list[TurnEle] | None = None
    cai_anlys: CaiAnlys | None = None
    action_result: ActionResult | None = None
    expected_command: str | None = None
    error: ErrorMessage | None = None