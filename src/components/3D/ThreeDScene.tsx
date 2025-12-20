import { Canvas } from "@react-three/fiber";
import { OrbitControls } from "@react-three/drei";
import GameScene from "./GameScene";
import { Perf } from "r3f-perf";
import CameraSetting from "./CameraSetting";




export default function ThreeDScene() {
    
    return (
        <Canvas
            camera={{
                fov: 45,
                near: 0.1,
                far: 200,
                position: [0, 4, 10]
            }}
        >
            <CameraSetting targetPosition={[0, 4, 0]}/>
            <GameScene />
            <OrbitControls />
            <Perf />
        </Canvas>)
}