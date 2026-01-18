import { shaderMaterial, useTexture } from "@react-three/drei";
import { extend, useFrame, useThree, type ThreeElement } from "@react-three/fiber";
import { DoubleSide, Mesh, SRGBColorSpace, Uniform } from "three";
import gameRulesVertex from './shaders/gameRulesVertex.glsl';
import gameRulesFragment from './shaders/gameRulesFragment.glsl';
import { useRef, useState } from "react";
import { atom, useAtom } from "jotai";
import { openRuleAtom } from "../NavBar";
import { cameraDefault, cameraTargetAtom } from "./CameraSetting";

const GameRulesMaterial = shaderMaterial(
    {

    },
    gameRulesVertex,
    gameRulesFragment
)

extend({ GameRulesMaterial })

declare module '@react-three/fiber' {
    interface ThreeElements {
        gameRulesMaterial: ThreeElement<typeof GameRulesMaterial>
    }
}

export const ruleExistAtom = atom(false);

export default function GameRules({...props}) {

    const [openRule] = useAtom(openRuleAtom);
    const [cameraTarget, setCameraTarget] = useAtom(cameraTargetAtom);
    const [exist, setExist] = useAtom(ruleExistAtom);

    const ruleTexture = useTexture('/textures/gameRules.jpg');
    ruleTexture.colorSpace = SRGBColorSpace;

    const gameRulesRef = useRef<Mesh>(null);
    const { camera } = useThree();

    const uniforms = useRef({
        uTexture: new Uniform(ruleTexture),
        Pi: new Uniform(Math.PI),
        uPosition: new Uniform(2.575),
        uOpacity: new Uniform(0),
    });

    const unrollRule = (delta: number) => {
        if(!gameRulesRef.current) {
            setExist(true);
        }

        if(uniforms.current.uOpacity.value < 1.0) {
            uniforms.current.uOpacity.value += 0.5 * delta;
        }

        if(uniforms.current.uOpacity.value >= 1.0 && uniforms.current.uPosition.value >= -2.575) {
            uniforms.current.uPosition.value -= 0.8 * delta;
        }
    }

    const rollRule = (delta: number) => {
        if(uniforms.current.uPosition.value <= 2.575) {
            uniforms.current.uPosition.value += 0.8 * delta;
        }
        if(uniforms.current.uPosition.value >= 2.575 && uniforms.current.uOpacity.value >= 0.0) {
            uniforms.current.uOpacity.value -= 0.5 * delta;
        }
        if(uniforms.current.uOpacity.value <= 0.0 && gameRulesRef.current) {
            setExist(false);
        }
    }

    useFrame((_, delta) => {
        if (openRule) {
            unrollRule(delta);
        } else {
            if(gameRulesRef.current) {
                rollRule(delta);
            }
            if(!camera.position.equals(cameraDefault.position)) {
                camera.position.copy(cameraDefault.position);
                setCameraTarget(cameraDefault.target);
            }
        }
    })

    return (
        <group {...props}>
            {exist && <mesh ref={gameRulesRef} position={[-2, 4, 8.5]}>
                <planeGeometry 
                    args={[5.15, 1.08, 80, 1]}
                />
                <gameRulesMaterial 
                    uniforms={uniforms.current}
                    side={DoubleSide}
                    transparent
                />
            </mesh>}
        </group>
    );
}