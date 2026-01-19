import { useFrame, useThree } from "@react-three/fiber";
import { useAtom } from "jotai";
import { useRef } from "react";
import { Euler, MathUtils, Quaternion, Vector3 } from "three";
import { openRuleAtom, startGameAtom } from "../NavBar";
import { ruleExistAtom } from "./GameRules";

export const cameraTarget = { value: new Vector3(0, 4, 0) };

export const cameraDefault = { 
    position: new Vector3(0, 4, 10), 
    target: new Vector3(0, 4, 0), 
    rotationZ: Math.PI * 0.2
};

export default function CameraSetting() {
    const { camera } = useThree();
    const [startGame] = useAtom(startGameAtom);
    const [ruleExist] = useAtom(ruleExistAtom);
    const [openRule] = useAtom(openRuleAtom);

    const gameCameraSetting = {
        position: new Vector3(8, 4, -15), 
        target: new Vector3(8, 0, -15), 
        rotationZ: -Math.PI * 0.3
    };


    const startCameraMove = () => {
        if(!startGame) return;
        camera.position.lerp(gameCameraSetting.position, 0.01);
        cameraTarget.value.lerp(gameCameraSetting.target, 0.01);
        // camera.rotation.z = gameCameraSetting.rotationZ;
    };

    const cameraAfterRule = () => {
            if(!camera.position.equals(cameraDefault.position) && ruleExist && !openRule) {
                camera.position.lerp(cameraDefault.position, 0.01);
                cameraTarget.value.lerp(cameraDefault.target, 0.01);
            }
    };
        
    useFrame(() => {
        camera.lookAt(cameraTarget.value);     
        startCameraMove();
        cameraAfterRule(); 
    });
;
    return null;
}