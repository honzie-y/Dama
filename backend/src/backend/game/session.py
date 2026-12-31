from .game import Game
from .state import GameUpdate
from fastapi import WebSocket
from ..robot.robot import Robot
from dataclasses import asdict

class GameSession:
    def __init__(self, game: Game, ws: WebSocket):
        self.game = game
        self.ws = ws
        self.robot = Robot()

    async def send_init_state(self):
        await self.ws.send_json(
            asdict(self.game.state)
        )

    async def send_update(self, update: GameUpdate):
        await self.ws.send_json((
            asdict(update)
        ))

    async def run(self):
        await self.send_init_state()

        while self.game.state.winner is None:
            turn = self.game.state.turn

            if self.game.state.players[turn].bot:
                command = self.robot.decide(self.game.state)
            else:
                command = await self.ws.receive_json()

            if command.type == "error":
                raise ValueError(command.message)
            
            update = self.game.process_command(command)

            await self.send_update(update)
 