import { useGLTF, useTexture } from "@react-three/drei";
import { DoubleSide } from "three";

export default function ChessPieces() {

    const { nodes } = useGLTF("/models/coin.glb") as any;

    const coinTexture = useTexture("/textures/coin1-texture.jpg");
    coinTexture.flipY = false;
  

    return (
    <group 
        position={[0, 0.422, 0]}
    >
        <mesh position={[-1.58, 0, -1.04]} scale={0.04} geometry={nodes.Cylinder.geometry}>
            <meshBasicMaterial map={coinTexture}/>
        </mesh>
    </group>);
}