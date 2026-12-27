from fastapi import APIRouter, WebSocket, WebSocketDisconnect
from fastapi.encoders import jsonable_encoder
from ..game.manager import GameManager
from . import schema
from uuid import UUID

router = APIRouter(prefix="/games", tags=["games"])

game_manager = GameManager()

@router.post("", status_code=201)
async def create_game(request: schema.CreateGameRequest):
    game = game_manager.create_game(request.player_amount)
    return {"game_id": game.game_id}


@router.websocket("/{game_id}/ws")
async def game_ws(ws: WebSocket, game_id: UUID):
    game = game_manager.get_game(game_id)

    if game is None:
        await ws.close(code=1008)
        return

    await ws.accept()

    try:
        await ws.send_json({
            "type": "game_initial_state",
            "data": jsonable_encoder(game)
        })

        while True:
            message = await ws.receive_json()

            game.process_command(message)