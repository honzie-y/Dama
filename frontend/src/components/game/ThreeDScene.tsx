import { Canvas } from "@react-three/fiber";
import GameScene from "./GameScene";
import { Perf } from "r3f-perf";
import CameraSetting, { cameraDefault } from "./CameraSetting";
import { OrbitControls } from "@react-three/drei";
import { Suspense } from "react";
import { Physics } from "@react-three/rapier";


export default function ThreeDScene() {

    return (
        <Canvas
            camera={{
                fov: 45,
                near: 0.1,
                far: 200,
                position: cameraDefault.position,
            }}
        >
            <Suspense>
                <Physics debug>
                    <CameraSetting />
                    <GameScene />
                    <Perf position="bottom-right"/>
                    <OrbitControls target={[8, 0, -15]}/>
                </Physics>
            </Suspense>
        </Canvas>)
}