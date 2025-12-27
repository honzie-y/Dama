import { shaderMaterial, useTexture } from "@react-three/drei";
import { extend, useFrame, useThree, type ThreeElement } from "@react-three/fiber";
import { DoubleSide, Mesh, SRGBColorSpace, Uniform, PerspectiveCamera, ShaderMaterial } from "three";
import gameRulesVertex from './shaders/gameRulesVertex.glsl';
import gameRulesFragment from './shaders/gameRulesFragment.glsl';
import { useEffect, useRef, useState } from "react";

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

export default function GameRules({...props}) {

    const ruleTexture = useTexture('/textures/gameRules.jpg');
    ruleTexture.colorSpace = SRGBColorSpace;

    const gameRulesRef = useRef<Mesh>(null);
    const { viewport, camera} = useThree();

    const curPosition = useRef(2.575);

    useEffect(() => {
        if(gameRulesRef.current && camera instanceof PerspectiveCamera) {
            const vFOV = (camera.fov * Math.PI) / 180;
            const height = 2 * Math.tan(vFOV / 2) * 5;
            const width = height * camera.aspect;

            (gameRulesRef.current.material as ShaderMaterial).uniforms.uWidth.value = width;

            gameRulesRef.current.scale.set(height * 0.9, height * 0.9, height * 0.9);
            gameRulesRef.current.position.setX(width / 2 - 0.3);
        }

    }, [viewport.width, viewport.height, camera instanceof PerspectiveCamera ? camera.aspect : 0]);

    useFrame((_, delta) => {
        if(gameRulesRef.current) {
            if(curPosition.current >= -2.575) {
                curPosition.current -= 0.2 * delta;
                (gameRulesRef.current.material as ShaderMaterial).uniforms.uPosition.value = curPosition.current;
            }
        }
    })

    return (
        <group {...props}>
            <mesh ref={gameRulesRef} position={[0, 4, 5]}>
                <planeGeometry 
                    args={[5.15, 1.08, 80, 1]}
                />
                <gameRulesMaterial 
                    uniforms={{
                        uTexture: new Uniform(ruleTexture),
                        Pi: new Uniform(Math.PI),
                        uWidth: new Uniform(1),
                        uPosition: new Uniform(2.575),
                    }}
                    side={DoubleSide}
                />
            </mesh>
        </group>
    );
}