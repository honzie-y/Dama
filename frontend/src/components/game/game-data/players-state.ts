import type { Texture } from "three";

type GameAction = 
| { type: 'ADD_PLAYER'; playerId: number; usrname: string; pawnsType: Texture }
| { type: 'UPDATE_SCORE'; playerId: number; points: number }
| { type: 'END_TURN' }
| { type: 'START_GAME'; playerNames: string[] }
| { type: 'RESET_GAME' };

type Pawns = {
    type: Texture;
    positions: [number, number, number][];
}

type Player = {
    id: number;
    usrname: string;
    score: number;
    pawns: Pawns;
}

type GameState = {
    players: Player[];
    currentPlayer: number;
    turnCount: number;
}

export const gameReducer = (state: GameState, action: GameAction) : GameState => {
    switch (action.type) {
        case 'ADD_PLAYER':
            return {
                ...state,
                players: [...state.players, {id: action.playerId, usrname: action.usrname, score: 0, pawns: {type: action.pawnsType, positions: new Array(20).fill([0, 0, 0])}}]
            }
        default:
            return state;
    }
}