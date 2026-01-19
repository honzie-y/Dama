import { useGLTF, useTexture } from "@react-three/drei";
import { startGameAtom } from "../NavBar";
import { useFrame } from "@react-three/fiber";
import { useAtom } from "jotai";
import { DoubleSide, MathUtils, Mesh, RepeatWrapping } from "three";
import { useRef } from "react";


export default function GameProcess() {
    const [startGame, setStartGame] = useAtom(startGameAtom);
    const { nodes } = useGLTF('/models/Pavillion.glb') as any;
    const pavillionRef = useRef<Mesh>(null);
        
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


    const startGameMove = () => {
      
      if(!startGame) return;
      if(pavillionRef.current) {
        pavillionRef.current.rotation.y = MathUtils.lerp(pavillionRef.current.rotation.y, 0, 0.01);
      }
    }
    

    useFrame(() => {
      startGameMove();

    });

    return <group >
      <mesh
        geometry={nodes.Pavilion.geometry}
        position={[8, 0, -15]} 
        rotation={[0, -Math.PI * 0.3, 0]}
        ref={pavillionRef}
      >
        <meshBasicMaterial map={pavillionBaked}/>
      </mesh>
      {/* <mesh
        position={[8, 0.394, -15]}
        rotation={[Math.PI * 0.5, -Math.PI * 0, Math.PI * 0.3]}
        // rotation={[-Math.PI / 2, 0, Math.PI * 0.7]}
      >
        <planeGeometry args={[3.65, 2.06]}/>
        <meshBasicMaterial map={chessBoard} side={DoubleSide}/>
      </mesh> */}
      <mesh rotation={[-Math.PI / 2, 0, 0]} position={[8, -0.3, -15]}>
        <circleGeometry args={[12, 64]}/>
        <meshBasicMaterial map={forestGround}/>
      </mesh>
      </group>;
}