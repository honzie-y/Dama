import { useFrame, useThree } from "@react-three/fiber";
import { atom, useAtom } from "jotai";
import { Vector3 } from "three";

export const cameraTargetAtom = atom(new Vector3(0, 4, 0));

export const cameraDefault = { position: new Vector3(0, 4, 10), target: new Vector3(0, 4, 0)};

export default function CameraSetting() {
    const { camera } = useThree();

    const [cameraTarget] = useAtom(cameraTargetAtom);

    useFrame(() => {
        camera.lookAt(cameraTarget);
    });
;
    return null;
}