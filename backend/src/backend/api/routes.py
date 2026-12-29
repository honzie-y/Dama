from fastapi import APIRouter, WebSocket, WebSocketDisconnect
from fastapi.encoders import jsonable_encoder
from ..game.manager import GameManager
from ..game.session import GameSession
from . import schema
from uuid import UUID

router = APIRouter(prefix="/games", tags=["games"])

game_manager = GameManager()

@router.post("", status_code=201)
async def create_game(request: schema.CreateGameRequest):
    game = game_manager.create_game(request.player_amount)
    return {"game_id": game.game_id}


@router.websocket("/ws/{game_id}")
async def game_ws(ws: WebSocket, game_id: UUID):
    game = game_manager.get_game(game_id)

    if game is None:
        await ws.close(code=1008)
        return

    await ws.accept()

    session = GameSession(game, ws)

    try:
        await session.run()
        await ws.close()
    except WebSocketDisconnect:
        pass
    finally:
        if game.state.winner is not None:
            game_manager.remove_game(game_id)