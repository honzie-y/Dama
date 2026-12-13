import { useAtom } from "jotai";
import { useState } from "react";
import { diceResetKeyAtom, diceThrowAtom } from "../../../utils/global-state";
import './game-panel.css';


export default function GamePanels() {
    const [openClassOne, setOpenClassOne] = useState("");
    const [openClassTwo, setOpenClassTwo] = useState("");
    const [openClassThree, setOpenClassThree] = useState("");
    const [_, setResetDiceKey] = useAtom(diceResetKeyAtom);
    const [diceThrow, setDiceThrow] = useAtom(diceThrowAtom);

    const togglePanelOne = () => {
        openClassOne === "" ? setOpenClassOne("game-panel-open") : setOpenClassOne("");
    }
   
    const togglePanelTwo = () => {
        openClassTwo === "" ? setOpenClassTwo("game-panel-open") : setOpenClassTwo("");
    }

    const togglePanelThree = () => {
        openClassThree === "" ? setOpenClassThree("game-panel-open") : setOpenClassThree("");
    }


    return <>
        <div className={`game-panel game-panel-one ${openClassOne}`} onClick={togglePanelOne}>
            <p className="game-panel-title">我的马棋</p>
        </div>
        <div className={`game-panel game-panel-two ${openClassTwo}`} onClick={togglePanelTwo}>
            <p className="game-panel-title">博采记录</p>
        </div>
        <div className={`game-panel game-panel-three ${openClassThree}`} onClick={togglePanelThree}>
            <p className="game-panel-title">奖惩统计</p>
        </div>
        <button disabled={diceThrow} className={`dice-button`} onClick={() => {setResetDiceKey(prev => prev + 1); setDiceThrow(true);}}>
            <p className="dice-button-text">掷骰子</p>
        </button>
    </>;
}