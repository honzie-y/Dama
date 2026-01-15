import { shaderMaterial, useTexture } from "@react-three/drei";
import { extend, useFrame, useThree, type ThreeElement } from "@react-three/fiber";
import { DoubleSide, Mesh, SRGBColorSpace, Uniform, PerspectiveCamera, ShaderMaterial } from "three";
import gameRulesVertex from './shaders/gameRulesVertex.glsl';
import gameRulesFragment from './shaders/gameRulesFragment.glsl';
import { useEffect, useRef } from "react";
import { useAtom } from "jotai";
import { openRuleAtom } from "../NavBar";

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

    const [openRule] = useAtom(openRuleAtom);

    const ruleTexture = useTexture('/textures/gameRules.jpg');
    ruleTexture.colorSpace = SRGBColorSpace;

    const gameRulesRef = useRef<Mesh>(null);
    const { viewport, camera } = useThree();

    const uniforms = useRef({
        uTexture: new Uniform(ruleTexture),
        Pi: new Uniform(Math.PI),
        uPosition: new Uniform(2.575),
    });

    useEffect(() => {
        if(gameRulesRef.current && camera instanceof PerspectiveCamera) {
            const vFOV = (camera.fov * Math.PI) / 180;
            const height = 2 * Math.tan(vFOV / 2) * 5;
            const width = height * camera.aspect;

            // gameRulesRef.current.scale.set(height * 0.4, height * 0.4, height * 0.4);
            // gameRulesRef.current.position.setX(2.575);
        }

    }, [viewport.width, viewport.height, camera instanceof PerspectiveCamera ? camera.aspect : 0]);

    const unrollRule = (delta: number) => {
        if(uniforms.current.uPosition.value >= -2.575) {
            uniforms.current.uPosition.value -= 0.5 * delta;
        }
    }

    const rollRule = (delta: number) => {
        if(uniforms.current.uPosition.value <= 2.575) {
            uniforms.current.uPosition.value += 0.5 * delta;
        }
    }

    useFrame((_, delta) => {
        if (gameRulesRef.current) {
            if (openRule) {
                unrollRule(delta);
            } else {
                rollRule(delta);
            }
        }
    })

    return (
        <group {...props}>
            <mesh ref={gameRulesRef} position={[0, 4, 6]}>
                <planeGeometry 
                    args={[5.15, 1.08, 80, 1]}
                />
                <gameRulesMaterial 
                    uniforms={uniforms.current}
                    side={DoubleSide}
                />
            </mesh>
        </group>
    );
}