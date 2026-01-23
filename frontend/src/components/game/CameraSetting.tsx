import { useFrame, useThree } from "@react-three/fiber";
import { useAtom } from "jotai";
import { Vector3 } from "three";
import { gameInProcessAtom, openRuleAtom, ruleExistAtom, ruleTransparentAtom, startGameAtom } from "../../utils/global-state.ts";


export const cameraTarget = { value: new Vector3(8, 0, -15) }; // default: Vector3(0, 4, 0)

export const cameraDefault = { 
    position: new Vector3(8, 3, -14), // default: Vector3(0, 4, 10)
    target: new Vector3(0, 4, 0), 
};

export default function CameraSetting() {
    const { camera } = useThree();
    const [startGame] = useAtom(startGameAtom);
    const [openRule] = useAtom(openRuleAtom);
    const [ruleExist, setRuleExist] = useAtom(ruleExistAtom);
    const [ruleTransparent] = useAtom(ruleTransparentAtom);
    const [gameInProcess, setGameInProcess] = useAtom(gameInProcessAtom);

    const DISTANCE_THRESHOLD = 0.001;
    const RULE_THRESHOLD = 0.02;

    const gameCameraSetting = {
        position: new Vector3(8, 3, -13), 
        target: new Vector3(8, 0, -15), 
    };

    const startCameraMove = (delta: number) => {
        if(!startGame) return;
        if(gameInProcess) return;
        // if(camera.position.equals(gameCameraSetting.position) && cameraTarget.value.equals(gameCameraSetting.target)) return;
        if(camera.position.distanceTo(gameCameraSetting.position) < DISTANCE_THRESHOLD 
        && cameraTarget.value.distanceTo(gameCameraSetting.target) < DISTANCE_THRESHOLD) {
            camera.position.copy(gameCameraSetting.position);
            cameraTarget.value.copy(gameCameraSetting.target);
            setGameInProcess(true);
            return;
        }
        camera.position.lerp(gameCameraSetting.position, 0.5 * delta);
        cameraTarget.value.lerp(gameCameraSetting.target, 0.5 * delta);
    };

    const cameraAfterRule = (delta: number) => {
        if (openRule || !ruleExist) return;
        if (camera.position.distanceTo(cameraDefault.position) < RULE_THRESHOLD
        && cameraTarget.value.distanceTo(cameraDefault.target) < RULE_THRESHOLD && ruleTransparent) {
            camera.position.copy(cameraDefault.position);
            cameraTarget.value.copy(cameraDefault.target);
            setRuleExist(false);
        }
        camera.position.lerp(cameraDefault.position, 0.6 * delta);
        cameraTarget.value.lerp(cameraDefault.target, 0.6 * delta);
    };
        
    useFrame((_, delta) => {
       
        camera.lookAt(cameraTarget.value);
        
        startCameraMove(delta);
        cameraAfterRule(delta); 
    });
;
    return null;
}