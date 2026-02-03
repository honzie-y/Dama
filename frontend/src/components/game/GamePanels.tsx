import { useAtom } from "jotai";
import { useState } from "react";
import { diceResetKeyAtom } from "../../utils/global-state";


export default function GamePanels() {
    const [openClassOne, setOpenClassOne] = useState("");
    const [openClassTwo, setOpenClassTwo] = useState("");
    const [resetDiceKey, setResetDiceKey] = useAtom(diceResetKeyAtom);

    const togglePanelOne = () => {
        openClassOne === "" ? setOpenClassOne("game-panel-open") : setOpenClassOne("");
    }
   
    const togglePanelTwo = () => {
        openClassTwo === "" ? setOpenClassTwo("game-panel-open") : setOpenClassTwo("");
    }

    

    return <>
        <div className={`game-panel game-panel-one ${openClassOne}`} onClick={togglePanelOne}>
            <p className="game-panel-title">我的马棋</p>
        </div>
        <div className={`game-panel game-panel-two ${openClassTwo}`} onClick={togglePanelTwo}>
            <p className="game-panel-title">我的博采</p>
        </div>
        <div className="game-info-panel">
            <p className="game-info-panel-title">奖惩统计</p>
        </div>
        <div className="dice-button" onClick={() => setResetDiceKey(prev => prev + 1)}>
            <p className="dice-button-text">掷骰子</p>
        </div>
    </>;
}