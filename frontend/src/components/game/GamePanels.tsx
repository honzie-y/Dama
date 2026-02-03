import { useState } from "react";


export default function GamePanels() {
    const [openClassOne, setOpenClassOne] = useState("");
    const [openClassTwo, setOpenClassTwo] = useState("");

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
    </>;
}