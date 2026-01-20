import { useAtom } from "jotai";
import ThreeDScene from "../../components/game/ThreeDScene";
import NavBar, { openRuleAtom, startGameAtom } from "../../components/NavBar";
import BackButton from "../../components/BackButton";
import { ruleExistAtom } from "../../components/game/GameRules";

export default function Home() {

    const [openRule, setOpenRule] = useAtom(openRuleAtom);
    const [ruleExist] = useAtom(ruleExistAtom);
    const [startGame] = useAtom(startGameAtom);

    return <main className="home-main">
         <div className="scene-3d">
            <ThreeDScene />
        </div>
        {/* {!(openRule || ruleExist) && !startGame && <NavBar/>} */}
        {openRule && <BackButton onClick={() => setOpenRule(false)}/>}
    </main>
}