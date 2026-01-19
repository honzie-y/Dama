import { startGameAtom } from "../NavBar";
import { useFrame } from "@react-three/fiber";
import { useAtom } from "jotai";


export default function GameProcess() {
    const [startGame, setStartGame] = useAtom(startGameAtom);
    

    useFrame(() => {


    });

    return null;
}