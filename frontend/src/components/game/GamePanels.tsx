import { useState } from "react";


export default function GamePanels() {
    const [openClass, setOpenClass] = useState("");

    const openPanel = () => {
        if(openClass === "") {
            setOpenClass("game-panel-open");
        }
    }
   
    

    return <>
        <div className={`game-panel game-panel-one ${openClass}`} onClick={openPanel}>
            <p className="game-panel-title">当前分数</p>
        </div>
    </>;
}