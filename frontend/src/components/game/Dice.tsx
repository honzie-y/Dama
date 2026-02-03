import { useGLTF, useTexture } from "@react-three/drei"
import { InstancedRigidBodies, RigidBody } from "@react-three/rapier";
import { useAtom } from "jotai";
import { useEffect, useMemo, useRef } from "react";
import { ShaderMaterial, Uniform } from "three";
import { diceResetKeyAtom } from "../../utils/global-state";

const vertex = `
    varying vec2 vUv;
    varying vec3 vPosition;

    void main() {
    
        vec4 modelPosition = modelMatrix * instanceMatrix * vec4(position, 1.0);
        vec4 viewPosition = viewMatrix * modelPosition;
        vec4 projectionPosition = projectionMatrix * viewPosition;
        gl_Position = projectionPosition;

        // varyings
        vUv = uv;
        vPosition = position;
    }`;

const fragment = `
    uniform sampler2D uTexture;

    varying vec2 vUv;
    varying vec3 vPosition;

    void main() {

        vec4 textureColor = texture2D(uTexture, vUv);

        gl_FragColor = vec4(textureColor.rgb, 0.9);
    }`;

interface Dice {
    key: string;
    position: [number, number, number];
    rotation: [number, number, number];
    scale: number;
}

export default function Dice() {
     const { nodes } = useGLTF('/models/dice.glb') as any;
     const diceTexture = useTexture("/textures/dice_baked.jpg");
     diceTexture.flipY = false;

     const diceMaterial = useMemo(() => 
        new ShaderMaterial({
        vertexShader: vertex,
        fragmentShader: fragment,
        uniforms: {uTexture: new Uniform(diceTexture)}
     }), [diceTexture]);


    const dices: Dice[] = [
        {
            key: 'dice_1',
            position: [0, 1.2, 0],
            rotation: [2 * Math.PI * Math.random(), 0, 2 * Math.PI * Math.random()],
            scale: 0.2,
        },
        {
            key: 'dice_2',
            position: [0.15, 1.2, 0],
            rotation: [2 * Math.PI * Math.random(), 0, 2 * Math.PI * Math.random()],
            scale: 0.2,
        },
        {
            key: 'dice_3',
            position: [-0.15, 1.2, 0],
            rotation: [2 * Math.PI * Math.random(), 0, 2 * Math.PI * Math.random()],
            scale: 0.2,
        }
    ]

    const [resetKey] = useAtom(diceResetKeyAtom);


    return (
        <InstancedRigidBodies key={resetKey} instances={dices} restitution={0.3}>
            <instancedMesh 
                args={[undefined, undefined, 3]}
                geometry={nodes.dice.geometry} 
                material={diceMaterial}
            />
        </InstancedRigidBodies>
    );
}

useGLTF.preload('/models/dice.glb');