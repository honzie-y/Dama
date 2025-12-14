import { useGLTF } from "@react-three/drei"

export default function GameScene() {


    return <>
        <mesh>
            <boxGeometry args={[4, 4, 4]} />
            <meshStandardMaterial color="gold"/>
        </mesh>
    </>
}