import { useAtom } from "jotai"
import { openRuleAtom, startGameAtom} from "../../utils/global-state";
import { Link } from "react-router";
import './navbar.css';


export default function NavBar() {

    const [_, setOpenRule] = useAtom(openRuleAtom);
    const [__, setStartGame] = useAtom(startGameAtom);
    
    return <>
        <div className="nav-page nav-start-game" onClick={() => setStartGame(true)}>
            <h2>开始游戏</h2>
        </div>
        <div className="nav-page nav-game-rule" onClick={() => setOpenRule(true)}>
            <h2>打马游戏规则</h2>
        </div>
        <Link to={"/horse-coin"} className="nav-page nav-coins">
            <h2>打马钱币</h2>
        </Link>
        <Link to={"/game-intro"} className="nav-page nav-history">
            <h2>打马游戏简史</h2>
        </Link>
    </>
}