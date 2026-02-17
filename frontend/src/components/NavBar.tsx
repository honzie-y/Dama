import { atom, useAtom } from "jotai"
import { openRuleAtom, startGameAtom } from "../utils/global-state";
import { Link } from "react-router";


export default function NavBar() {

    const [openRule, setOpenRule] = useAtom(openRuleAtom);
    const [startGame, setStartGame] = useAtom(startGameAtom);
    
    return <>
        <div className="nav-page start-game" onClick={() => setStartGame(true)}>
            <h2>开始游戏</h2>
        </div>
        <div className="nav-page game-rule" onClick={() => setOpenRule(true)}>
            <img src="/icons/horse.png" alt="horse-icon" className="horse-icon"/>
            <h2>打马游戏规则</h2>
        </div>
        <Link to={"/horse-coin"} className="nav-page horse-coin-page">
            <img src="/icons/horse.png" alt="horse-icon" className="horse-icon"/>
            <h2>打马钱币</h2>
        </Link>
        <Link to={"/game-intro"} className="nav-page game-intro-page">
            <img src="/icons/horse.png" alt="horse-icon" className="horse-icon"/>
            <h2>打马游戏简史</h2>
        </Link>
    </>
}