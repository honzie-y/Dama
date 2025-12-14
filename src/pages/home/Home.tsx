import ThreeDScene from "../../components/3D/ThreeDScene";
import NavBar from "../../components/NavBar";

export default function Home() {
    return <main className="home-main">
         <div className="scene-3d">
            <ThreeDScene />
        </div>
        {/* <NavBar /> */}
    </main>
}