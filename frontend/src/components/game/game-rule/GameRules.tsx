import { shaderMaterial, useTexture } from "@react-three/drei";
import { extend, useFrame, useThree, type ThreeElement } from "@react-three/fiber";
import { DoubleSide, Mesh, SRGBColorSpace, Uniform, Vector3 } from "three";
import gameRulesVertex from '../shaders/gameRulesVertex.glsl';
import gameRulesFragment from '../shaders/gameRulesFragment.glsl';
import { useRef, useState } from "react";
import { useAtom } from "jotai";
import { cameraTarget } from "../CameraSetting";
import { openRuleAtom, ruleExistAtom, ruleTransparentAtom } from "../../../utils/global-state";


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


export default function GameRules() {

    const [openRule] = useAtom(openRuleAtom); // track if the user clicks the open rule or back button
    const [exist, setExist] = useAtom(ruleExistAtom); // tracks if the rule still exists
    const [ruleTransparent, setRuleTransparent] = useAtom(ruleTransparentAtom);

    const ruleTexture = useTexture('/textures/gameRules.jpg');
    ruleTexture.colorSpace = SRGBColorSpace;

    const gameRulesRef = useRef<Mesh>(null);

    const { camera, gl } = useThree();
    const [isDragging, setIsDragging] = useState(false);
    const [startX, setStartX] = useState(0);
    const [cameraStartX, setCameraStartX] = useState(0);

    // uniform values for game rules shader material
    const uniforms = useRef({
        uTexture: new Uniform(ruleTexture),
        Pi: new Uniform(Math.PI),
        uPosition: new Uniform(2.575),
        uOpacity: new Uniform(0),
    });

    const unrollRule = (delta: number) => {
        if(!gameRulesRef.current) {
            setRuleTransparent(false);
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
        if(uniforms.current.uOpacity.value <= 0.0) {
            setRuleTransparent(true);
        }
    }

    
      
      const handlePointerDown = (e: MouseEvent) => {
        if(!openRule) return;
        setIsDragging(true);
        setStartX(e.clientX);
        setCameraStartX(camera.position.x);
        gl.domElement.style.cursor = "grabbing";
      }
    
      const handlePointerMove = (e: MouseEvent) => {
        if(!isDragging) return;
    
        const deltaX = (e.clientX - startX) * 0.001;
        camera.position.x = cameraStartX - deltaX;
        cameraTarget.value = new Vector3(camera.position.x, 4, 0);
      }
    
      const handlePointerUp = () => {
        setIsDragging(false);
        gl.domElement.style.cursor = "default";
      }
    

    useFrame((_, delta) => {
        if (openRule) {
            unrollRule(delta);
        } else if(!openRule && !ruleTransparent) {
            rollRule(delta);
        }
    });

    return (
        <group 
            onPointerDown={handlePointerDown} 
            onPointerMove={handlePointerMove}
            onPointerUp={handlePointerUp}
            onPointerLeave={handlePointerUp}
        >
            {exist && <mesh ref={gameRulesRef} position={[-2, 4, 7]}>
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