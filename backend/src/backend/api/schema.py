from pydantic import BaseModel, Field

class CreateGameRequest(BaseModel):
    player_amount: int = Field(ge=2, le=5)