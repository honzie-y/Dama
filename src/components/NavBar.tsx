import { atom, useAtom } from "jotai"


const navbarInfo = [
    { name: "打马钱币", link: "/horse-coin"},
    { name: "打马游戏简史", link: "/game-intro"},
]

export const openRuleAtom = atom(false);

export const startGameAtom = atom(false);


export default function NavBar() {

    const [openRule, setOpenRule] = useAtom(openRuleAtom);
    const [startGame, setStartGame] = useAtom(startGameAtom);
    
    return <nav className="navbar">
         <div className="nav-page" onClick={() => setStartGame(true)}>
            <img src="/icons/horse.png" alt="horse-icon" className="horse-icon"/>
            <h2>开始游戏</h2>
        </div>
        <div className="nav-page" onClick={() => setOpenRule(true)}>
            <img src="/icons/horse.png" alt="horse-icon" className="horse-icon"/>
            <h2>打马游戏规则</h2>
        </div>
        {navbarInfo.map((page) => {
            return <a href={page.link} key={page.name} className="nav-page">
                <img src="/icons/horse.png" alt="horse-icon" className="horse-icon"/>
                <h2>{page.name}</h2>
            </a>
        })}
    </nav>
}