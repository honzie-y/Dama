import { useAtom } from "jotai";
import { initGameAtom } from "../../utils/global-state";
import { motion } from "motion/react";
import { useState } from "react";
import { useAuth } from "../../context/AuthContext";

const roomLevelOptions = [
    { id: "easy", value: "easy", name: "入门（1文筹码）"},
    { id: "medium", value: "medium", name: "中级（2文筹码）"},
    { id: "hard", value: "hard", name: "大师（3文筹码）"}
]

const roomSizeOptions = [
    { id: "two", value: 2, name: "2人"},
    { id: "three", value: 3, name: "3人"},
    { id: "four", value: 4, name: "4人"}
]

const playerTypeOptions = [
    { id: "real", value: "real", name: "真人"},
    { id: "bot", value: "bot", name: "机器"}
]


function GameMode() {

    const [initGame, setInitGame] = useAtom(initGameAtom);
    const [roomLevel, setRoomLevel] = useState("");
    const [roomSize, setRoomSize] = useState(0);
    const [playerType, setPlayerType] = useState("");
    const { auth } = useAuth();


    return <div className="game-mode-container">
        <motion.div
            initial={{y: -500, opacity: 0}}
            animate={{y: 0, opacity: 1}}
            exit={{y: -500, opacity: 0}}
            transition={{ duration: 0.3, ease: "easeInOut" }}
            style={{display: "flex", margin: "auto"}}
        >
        <div className="game-mode">
            <button className="game-mode-close" onClick={() => setInitGame(false)}></button>
            { auth ?  
            <form action="" className="game-mode-form">
                <h1>选择游戏模式</h1>
                <fieldset className="game-mode-fieldset">
                    <legend>选择游戏等级：</legend>
                    <div className="game-mode-options roomLevel-options">
                        {roomLevelOptions.map((option, _) => (
                            <div className="checkbox-wrapper">
                                <input type="radio" id={option.id} 
                                    name="roomLevel" value={option.value}
                                    checked={roomLevel === option.value}
                                    onChange={(e) => {setRoomLevel(e.target.value)}}/>
                                <label htmlFor={option.id}>{option.name}</label>
                            </div>
                        ))}
                    </div>
                </fieldset>
                
                <fieldset className="game-mode-fieldset">
                    <legend>选择玩家数量：</legend>
                    <div className="game-mode-options">
                        {roomSizeOptions.map((option, _) => (
                            <div className="checkbox-wrapper">
                                <input type="radio" id={option.id} 
                                    name="roomSize" value={option.value}
                                    checked={roomSize === option.value}
                                    onChange={(e) => {setRoomSize(parseInt(e.target.value))}}
                                />
                                <label htmlFor={option.id}>{option.name}</label>
                            </div>
                        ))}
                    </div>
                </fieldset>

                {roomSize === 2 &&
                <fieldset className="game-mode-fieldset">
                    <legend>选择玩家类型：</legend>
                    <div className="game-mode-options">
                        {playerTypeOptions.map((option, _) => (
                            <div className="checkbox-wrapper">
                                <input type="radio" id={option.id} 
                                    name="playerType" value={option.value}
                                    checked={playerType === option.value}
                                    onChange={(e) => {setPlayerType(e.target.value)}}
                                />
                                <label htmlFor={option.id}>{option.name}</label>
                            </div>
                        ))}
                    </div>
                </fieldset>}

                <button type="submit" disabled={roomLevel === "" || roomSize === 0 || (roomSize === 2 && playerType === "")}>进入游戏</button>
            </form> : 
            <div className="game-mode-noauth">
                <p>
                    是否要尝试与机器下一盘打马棋？
                </p>
                <button>进入游戏</button>
            </div>
            }
        </div>
        </motion.div>
    </div>
}

export default GameMode;