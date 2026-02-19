import { atom } from "jotai";

export const openRuleAtom = atom(false);
export const initGameAtom = atom(false);
export const startGameAtom = atom(false);
export const gameInProcessAtom = atom(false);
export const ruleExistAtom = atom(false);
export const ruleTransparentAtom = atom(true);
export const diceResetKeyAtom = atom(0);
export const diceThrowAtom = atom(true);