import { Canvas } from "@react-three/fiber";
import { Environment } from "@react-three/drei";
import GameScene from "./GameScene";




export default function ThreeDScene() {
    
    return (
        <Canvas
            camera={{
                fov: 75,
                near: 0.1,
                far: 1000,
                position: [0, 2, 10]
            }}
        >
            <GameScene />
            <Environment preset="city" />
        </Canvas>)
}