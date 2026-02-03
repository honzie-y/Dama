import { useGLTF, useTexture } from "@react-three/drei";
import { tilesInfo } from "./game-data/tiles-info";

export default function ChessPieces() {

    const { nodes } = useGLTF("/models/coin.glb") as any;

    const [coinTexture1, coinTexture2, coinTexture3, coinTexture4, coinTexture5] = useTexture([
        "/textures/coins/coin1-texture-cprsed.jpg",
        "/textures/coins/coin2-texture-cprsed.jpg",
        "/textures/coins/coin3-texture-cprsed.jpg",
        "/textures/coins/coin4-texture-cprsed.jpg",
        "/textures/coins/coin5-texture-cprsed.jpg",
    ]);
    coinTexture1.flipY = false;
    coinTexture2.flipY = false;
    coinTexture3.flipY = false;
    coinTexture4.flipY = false;
    coinTexture5.flipY = false;
  

    return (
    <group 
        position={[0, 0.423, 0]}
    >
        <mesh position={tilesInfo[0].pos1} scale={0.06} geometry={nodes.Cylinder.geometry}>
            <meshBasicMaterial map={coinTexture1} color={"#e1d0ae"}/>
        </mesh>
        <mesh position={tilesInfo[0].pos2} scale={0.06} geometry={nodes.Cylinder.geometry}>
            <meshBasicMaterial map={coinTexture2} color={"#e1d0ae"}/>
        </mesh>
        <mesh position={tilesInfo[0].pos3} scale={0.06} geometry={nodes.Cylinder.geometry}>
            <meshBasicMaterial map={coinTexture3} color={"#e1d0ae"}/>
        </mesh>
        <mesh position={tilesInfo[0].pos4} scale={0.06} geometry={nodes.Cylinder.geometry}>
            <meshBasicMaterial map={coinTexture4} color={"#e1d0ae"}/>
        </mesh>
    </group>);
}

useTexture.preload([
    "/textures/coin1-texture-cprsed.jpg",
    "/textures/coin2-texture-cprsed.jpg",
    "/textures/coin3-texture-cprsed.jpg",
    "/textures/coin4-texture-cprsed.jpg",
    "/textures/coin5-texture-cprsed.jpg",
]);