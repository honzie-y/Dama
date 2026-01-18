import { Canvas } from "@react-three/fiber";
import GameScene from "./GameScene";
import { Perf } from "r3f-perf";
import CameraSetting, { cameraDefault } from "./CameraSetting";
import { Vector3 } from "three";


export default function ThreeDScene() {

    return (
        <Canvas
            camera={{
                fov: 45,
                near: 0.1,
                far: 200,
                position: cameraDefault.position
            }}
        >
            <CameraSetting />
            <GameScene />
            <Perf />
        </Canvas>)
}