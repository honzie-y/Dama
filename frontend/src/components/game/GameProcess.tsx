import { useGLTF, useTexture } from "@react-three/drei";
import { startGameAtom } from "../NavBar";
import { useFrame } from "@react-three/fiber";
import { useAtom } from "jotai";
import { DoubleSide, MathUtils, Mesh, RepeatWrapping, SRGBColorSpace, Uniform} from "three";
import { useRef } from "react";
import chessBoardVertex from "./shaders/chessBoardVertex.glsl";
import chessBoardFragment from "./shaders/chessBoardFragment.glsl";


export default function GameProcess() {
    const [startGame, setStartGame] = useAtom(startGameAtom);
    const { nodes } = useGLTF('/models/Pavillion.glb') as any;
    const pavillionRef = useRef<Mesh>(null);
        
    const [pavillionBaked, forestGround, chessBoard] = useTexture(
        [
            '/textures/PavillionBaked.jpg',
            '/textures/forrest_ground_01_diff_1k.jpg',
            '/textures/chess-board.jpg'
        ]);

    pavillionBaked.flipY = false;
    forestGround.flipY = false;
    chessBoard.flipY = false;
    chessBoard.colorSpace = SRGBColorSpace;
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

    return (
    <group 
      position={[8, 0, -15]} 
      rotation={[0, -Math.PI * 0.3, 0]}
      ref={pavillionRef}
    >
      <mesh
        geometry={nodes.Pavilion.geometry}
      >
        <meshBasicMaterial map={pavillionBaked}/>
      </mesh>
      <mesh
        position={[0, 0.394, 0]}
        rotation={[Math.PI * 0.5, -Math.PI * 0, 0]}
      >
        <planeGeometry args={[2.86, 2.16]}/>
        <shaderMaterial 
          vertexShader={chessBoardVertex}
          fragmentShader={chessBoardFragment}
          uniforms={{
            uTexture: new Uniform(chessBoard)
          }}
          side={DoubleSide} 
        />
      </mesh>
      
      <mesh rotation={[-Math.PI / 2, 0, 0]} position={[0, -0.3, 0]}>
        <circleGeometry args={[12, 64]}/>
        <meshBasicMaterial map={forestGround}/>
      </mesh>
      </group>);
}