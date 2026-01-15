import { useAtom } from "jotai";
import ThreeDScene from "../../components/3D/ThreeDScene";
import NavBar, { openRuleAtom } from "../../components/NavBar";
import BackButton from "../../components/BackButton";

export default function Home() {

    const [openRule, setOpenRule] = useAtom(openRuleAtom);

    return <main className="home-main">
         <div className="scene-3d">
            <ThreeDScene />
        </div>
        {!openRule && <NavBar/>}
        {openRule && <BackButton onClick={() => setOpenRule(false)}/>}
    </main>
}