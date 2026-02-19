import { useAtom } from "jotai";
import ThreeDScene from "../../components/game/ThreeDScene";
import BackButton from "../../components/BackButton";
import { gameInProcessAtom, initGameAtom, openRuleAtom, ruleExistAtom, startGameAtom } from "../../utils/global-state";
import GamePanels from "../../components/game/GamePanels";
import NavBar from "../../components/NavBar";
import MiniProfile from "../../components/MiniProfile";
import GameMode from "../../components/game/GameMode";
import { AnimatePresence } from "motion/react";

export default function Home() {

    const [openRule, setOpenRule] = useAtom(openRuleAtom);
    const [ruleExist] = useAtom(ruleExistAtom);
    const [startGame] = useAtom(startGameAtom);
    const [gameInProcess] = useAtom(gameInProcessAtom);
    const [initGame] = useAtom(initGameAtom);

    return <main className="home-main">
         <div className="scene-3d">
            <ThreeDScene />
        </div>
        {!(openRule || ruleExist) && !startGame && <NavBar/>}
        {openRule && <BackButton onClick={() => setOpenRule(false)} name="返回"/>}
        {startGame && gameInProcess && <GamePanels />}
        <MiniProfile />
        <AnimatePresence>
        {initGame && <GameMode />}
        </AnimatePresence>
    </main>
}