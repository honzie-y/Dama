from uuid import UUID
from .game import Game

class GameManager:
    def __init__(self):
        self.games: dict[UUID, Game] = {}

    def create_game(self, amount: int) -> Game:
        game = Game(amount=amount)
        self.games[game.game_id] = game
        return game

    def get_game(self, game_id: UUID) -> Game | None:
        return self.games.get(game_id)

    def remove_game(self, game_id: UUID):
        self.games.pop(game_id)