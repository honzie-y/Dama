import { useGLTF, useTexture } from "@react-three/drei";
import { useFrame } from "@react-three/fiber";
import { useAtom } from "jotai";
import { MathUtils, Mesh, MeshBasicMaterial, RepeatWrapping, ShaderMaterial, SRGBColorSpace, Uniform} from "three";
import { useMemo, useRef } from "react";
import chessBoardVertex from "./shaders/chessBoardVertex.glsl";
import chessBoardFragment from "./shaders/chessBoardFragment.glsl";
import { startGameAtom } from "../../utils/global-state";
import ChessPieces from "./ChessPieces";
import Dice from "./Dice";
import { RigidBody } from "@react-three/rapier";


export default function GameProcess() {
    const [startGame, setStartGame] = useAtom(startGameAtom);
    const { nodes } = useGLTF('/models/Pavillion.glb') as any;
    const pavillionRef = useRef<Mesh>(null);
    const DISTANCE_THRESHOLD = -0.001;
        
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

    const chessBoardMaterials = useMemo(() => [
      new MeshBasicMaterial({color: "#51462a"}),
      new MeshBasicMaterial({color: "#51462a"}),
      new MeshBasicMaterial({color: "#51462a"}),
      new MeshBasicMaterial({color: "#51462a"}),
      new MeshBasicMaterial({color: "#51462a"}),
      new ShaderMaterial({
        uniforms: {
          uTexture: new Uniform(chessBoard)
        },
        vertexShader: chessBoardVertex,
        fragmentShader: chessBoardFragment
      }),
      ],[chessBoard]);


    const startGameMove = (delta: number) => {
      if(!startGame) return;
      if(!pavillionRef.current) return;
      if(pavillionRef.current.rotation.y >= DISTANCE_THRESHOLD) {
        pavillionRef.current.rotation.y = 0;
        return;
      }
      pavillionRef.current.rotation.y = MathUtils.lerp(pavillionRef.current.rotation.y, 0, 0.2 * delta * Math.PI);
    }

    
    useFrame((_, delta) => {
      startGameMove(delta);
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
      <RigidBody type="fixed">
        <mesh
          position={[0, 0.4, 0]}
          rotation={[Math.PI * 0.5, 0, 0]}
          material={chessBoardMaterials}
        >
          <boxGeometry args={[3.6, 2.16, 0.04]}/>
        </mesh>
      </RigidBody>
      <mesh rotation={[-Math.PI / 2, 0, 0]} position={[0, -0.3, 0]}>
        <circleGeometry args={[12, 64]}/>
        <meshBasicMaterial map={forestGround}/>
      </mesh>
      {startGame && <ChessPieces />}
      {startGame && <Dice />}
    </group>);
}