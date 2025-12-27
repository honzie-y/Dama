import { useGLTF, useTexture } from "@react-three/drei";
import { MeshBasicMaterial, RepeatWrapping } from "three"; 
import GameRules from "./GameRules";


export default function GameScene({...props}) {

    const { nodes } = useGLTF('/models/Pavillion.glb') as any;


    const [pavillionBaked, forestGround, chessBoard] = useTexture(
        [
            '/textures/PavillionBaked.jpg',
            '/textures/forrest_ground_01_diff_1k.jpg',
            '/textures/1430px-李清照打馬圖.jpg'
        ]);
    pavillionBaked.flipY = false;
    forestGround.flipY = false;
    chessBoard.flipY = false;
    forestGround.repeat.set(15, 15);
    forestGround.wrapS = RepeatWrapping;
    forestGround.wrapT = RepeatWrapping;




    return (<>
      <mesh
        geometry={nodes.Pavilion.geometry}
        position={[8, 0, -15]} 
        rotation={[0, -Math.PI * 0.3, 0]}
      >
        <meshBasicMaterial map={pavillionBaked}/>
      </mesh>
      <mesh
        position={[8, 0.394, -15]}
        rotation={[-Math.PI / 2, 0, Math.PI * 0.7]}
      >
        <planeGeometry args={[3.65, 2.06]}/>
        <meshBasicMaterial map={chessBoard}/>
      </mesh>
      <mesh rotation={[-Math.PI / 2, 0, 0]} position={[8, -0.3, -15]}>
        <circleGeometry args={[12, 64]}/>
        <meshBasicMaterial map={forestGround}/>
      </mesh>
      <GameRules/>
    </>)
}