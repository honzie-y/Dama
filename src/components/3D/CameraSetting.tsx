import { useFrame, useThree } from "@react-three/fiber";
import { Vector3 } from "three";

export default function CameraSetting({targetPosition}: {targetPosition: [number, number, number]}) {
    const { camera } = useThree();

    const lookAtVec = new Vector3(...targetPosition);

    useFrame(() => {
        camera.lookAt(lookAtVec);
    });
;
    return null;
}