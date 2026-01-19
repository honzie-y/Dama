import { useGLTF, useTexture } from "@react-three/drei";
import { DoubleSide, RepeatWrapping, Vector3 } from "three"; 
import GameRules from "./GameRules";
import { useAtom } from "jotai";
import { useState } from "react";
import { openRuleAtom } from "../NavBar";
import { useThree } from "@react-three/fiber";
import GameProcess from "./GameProcess";
import { cameraTarget } from "./CameraSetting";

export default function GameScene({}) {

    const { nodes } = useGLTF('/models/Pavillion.glb') as any;
    const [openRule] = useAtom(openRuleAtom);
    const [pavillionBaked, forestGround, chessBoard] = useTexture(
        [
            '/textures/PavillionBaked.jpg',
            '/textures/forrest_ground_01_diff_1k.jpg',
            '/textures/1430px-李清照打馬圖.jpg'
        ]);
    const { camera, gl } = useThree();
    const [isDragging, setIsDragging] = useState(false);
    const [startX, setStartX] = useState(0);
    const [cameraStartX, setCameraStartX] = useState(0);

    
    pavillionBaked.flipY = false;
    forestGround.flipY = false;
    chessBoard.flipY = false;
    forestGround.repeat.set(15, 15);
    forestGround.wrapS = RepeatWrapping;
    forestGround.wrapT = RepeatWrapping;

    const handlePointerDown = (e: MouseEvent) => {
      if(!openRule) return;
      setIsDragging(true);
      setStartX(e.clientX);
      setCameraStartX(camera.position.x);
      gl.domElement.style.cursor = "grabbing";
    }

    const handlePointerMove = (e: MouseEvent) => {
      if(!isDragging) return;

      const deltaX = (e.clientX - startX) * 0.001;
      camera.position.x = cameraStartX - deltaX;
      cameraTarget.value = new Vector3(camera.position.x, 4, 0);
    }

    const handlePointerUp = () => {
      setIsDragging(false);
      gl.domElement.style.cursor = "default";
    }


    return (<group>
      <group >
      <mesh
        geometry={nodes.Pavilion.geometry}
        position={[8, 0, -15]} 
        rotation={[0, -Math.PI * 0.3, 0]}
      >
        <meshBasicMaterial map={pavillionBaked}/>
      </mesh>
      <mesh
        position={[8, 0.394, -15]}
        rotation={[Math.PI * 0.5, -Math.PI * 0, Math.PI * 0.3]}
        // rotation={[-Math.PI / 2, 0, Math.PI * 0.7]}
      >
        <planeGeometry args={[3.65, 2.06]}/>
        <meshBasicMaterial map={chessBoard} side={DoubleSide}/>
      </mesh>
      <mesh rotation={[-Math.PI / 2, 0, 0]} position={[8, -0.3, -15]}>
        <circleGeometry args={[12, 64]}/>
        <meshBasicMaterial map={forestGround}/>
      </mesh>
      </group>
      <GameRules 
        onPointerDown={handlePointerDown} 
        onPointerMove={handlePointerMove}
        onPointerUp={handlePointerUp}
        onPointerLeave={handlePointerUp}
      />
      <GameProcess />
    </group>)
}