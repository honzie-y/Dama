import { Canvas } from "@react-three/fiber";
import GameScene from "./GameScene";
import { Perf } from "r3f-perf";
import CameraSetting, { cameraDefault, gameCameraSetting } from "./CameraSetting";
import { OrbitControls } from "@react-three/drei";
import { Suspense } from "react";
import { Physics } from "@react-three/rapier";


export default function ThreeDScene() {

    return (
        <Canvas
            camera={{
                position: cameraDefault.position,
            }}
        >
            <Suspense>
                <Physics>
                    <CameraSetting />
                    <GameScene />
                    {/* <Perf position="bottom-right"/> */}
                    <OrbitControls 
                        enabled={false} 
                        // target={[8, 0, -15]}  // original: [8, 0, -15]
                        minDistance={2} 
                        maxDistance={6}
                        maxPolarAngle={Math.PI / 3}
                    />
                </Physics>
            </Suspense>
        </Canvas>)
}