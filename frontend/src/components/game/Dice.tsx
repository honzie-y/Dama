import { useGLTF, useTexture } from "@react-three/drei"
import { euler, RigidBody, type RapierRigidBody } from "@react-three/rapier";
import { useAtom } from "jotai";
import { useCallback, useEffect, useMemo, useRef, type Ref } from "react";
import { Euler, Quaternion, ShaderMaterial, Uniform, Vector3 } from "three";
import { dicePointsAtom, diceResetKeyAtom } from "../../utils/global-state";

const vertex = `
    varying vec2 vUv;
    varying vec3 vPosition;

    void main() {
    
        vec4 modelPosition = modelMatrix * vec4(position, 1.0);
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


    const dices: Dice[] = useMemo(() => [
        {
            key: 'dice_0',
            position: [0, 1.2, 0],
            rotation: [2 * Math.PI * Math.random(), 0, 2 * Math.PI * Math.random()],
            scale: 0.2,
        },
        {
            key: 'dice_1',
            position: [0.15, 1.2, 0],
            rotation: [2 * Math.PI * Math.random(), 0, 2 * Math.PI * Math.random()],
            scale: 0.2,
        },
        {
            key: 'dice_2',
            position: [-0.15, 1.2, 0],
            rotation: [2 * Math.PI * Math.random(), 0, 2 * Math.PI * Math.random()],
            scale: 0.2,
        }
    ], []);

    const [diceResetKey] = useAtom(diceResetKeyAtom);
    const [dicePoints, setDicePoints] = useAtom(dicePointsAtom);
    const dicesRef = useRef<RapierRigidBody[]>([]);

    const getPointAfterSleep = useCallback((index: number) => {
        if(dicesRef.current[index]) {
            const body = dicesRef.current[index];
            const rotation = body.rotation();
            const quaternion = new Quaternion(rotation.x, rotation.y, rotation.z, rotation.w);
            const faces = [
                {value: 1, direction: new Vector3(0, 1, 0)},
                {value: 6, direction: new Vector3(0, -1, 0)},
                {value: 2, direction: new Vector3(0, 0, -1)},
                {value: 5, direction: new Vector3(0, 0, 1)},
                {value: 3, direction: new Vector3(-1, 0, 0)},
                {value: 4, direction: new Vector3(1, 0, 0)},
            ]

            let topFace = 0;
            const worldUp = new Vector3(0, 1, 0);
            let maxDot = -Infinity;

            for(const face of faces) {
                const worldDirection = face.direction.clone().applyQuaternion(quaternion);

                const dot = worldDirection.dot(worldUp);

                if(dot > maxDot) {
                    maxDot = dot;
                    topFace = face.value;
                }
            }

            setDicePoints(dicePoints.map((value, i) => i == index ? topFace : value));
        }
    }, []);


    return (
        <group>
        {dices.map((dice, index) => (
            <RigidBody
                ref={(el) => {
                    if (el) {
                        dicesRef.current[index] = el;
                    }
                }}
                key={`${dice.key}-${diceResetKey}`} 
                restitution={0.3}
                rotation={dice.rotation}
                position={dice.position}
                scale={dice.scale}
                onSleep={() => getPointAfterSleep(index)}
            >
                <mesh
                    geometry={nodes.dice.geometry}
                >
                    <shaderMaterial
                        vertexShader={vertex}
                        fragmentShader={fragment}
                        uniforms={{uTexture: new Uniform(diceTexture)}}
                    />
                </mesh>
            </RigidBody>
        ) )}
        </group>
    );
}

useGLTF.preload('/models/dice.glb');