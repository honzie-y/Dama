import { useFrame, useThree } from "@react-three/fiber";
import { useAtom } from "jotai";
import { useRef } from "react";
import { MathUtils, Quaternion, Vector3 } from "three";
import { openRuleAtom, startGameAtom } from "../NavBar";
import { ruleExistAtom } from "./GameRules";

export const cameraTarget = { value: new Vector3(8, 0, -15) }; // default: Vector3(0, 4, 0)

export const cameraDefault = { 
    position: new Vector3(8, 4, -15), // default: Vector3(0, 4, 10)
    target: new Vector3(0, 4, 0), 
    rotationZ: Math.PI * 0.2
};

export default function CameraSetting() {
    const { camera } = useThree();
    const [startGame] = useAtom(startGameAtom);
    const [ruleExist] = useAtom(ruleExistAtom);
    const [openRule] = useAtom(openRuleAtom);
    let cameraRotated = false;

    const gameCameraSetting = {
        position: new Vector3(8, 4, -15), 
        target: new Vector3(8, 0, -15), 
        rotationZ: -Math.PI * 0.3,
        threshold: 0.001,
    };


    // how to lerp rotation.z or all of them together // use quaternion
    const startCameraMove = () => {
        if(!startGame) return;
        camera.position.lerp(gameCameraSetting.position, 0.01);
        cameraTarget.value.lerp(gameCameraSetting.target, 0.01);
    };

    const cameraAfterRule = () => {
            if(!camera.position.equals(cameraDefault.position) && ruleExist && !openRule) {
                camera.position.lerp(cameraDefault.position, 0.01);
                cameraTarget.value.lerp(cameraDefault.target, 0.01);
            }
    };
        
    useFrame((state, delta) => {
       
        camera.lookAt(cameraTarget.value);
        camera.rotation.z = -Math.PI * 0.3;
        
        startCameraMove();
        cameraAfterRule(); 
    });
;
    return null;
}