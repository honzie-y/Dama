import { Instance, Instances, useGLTF, useTexture } from "@react-three/drei"
import { useEffect, useMemo, useRef } from "react";
import { ShaderMaterial, Uniform } from "three";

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

export default function Dice() {
     const { nodes } = useGLTF('/models/dice.glb') as any;
     const diceTexture = useTexture("/textures/dice_baked.jpg");
     diceTexture.flipY = false;

     console.log(nodes)

     const diceMaterial = useMemo(() => 
        new ShaderMaterial({
        vertexShader: vertex,
        fragmentShader: fragment,
        uniforms: {uTexture: new Uniform(diceTexture)}
     }), [diceTexture]);

    

   

    return (
        <Instances geometry={nodes.dice.geometry} material={diceMaterial}>
            <Instance scale={0.2} position={[0, 0.48, 0]} rotation={[0, 0, 0]}/>
            <Instance scale={0.2} position={[0.2, 0.48, 0]}/>
            <Instance scale={0.2} position={[-0.2, 0.48, 0]}/>
        </Instances>
    );
}

useGLTF.preload('/models/dice.glb');