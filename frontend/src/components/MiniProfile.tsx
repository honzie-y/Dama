import { Link } from "react-router";
import { useAuth } from "../context/AuthContext";
import useLogout from "../hooks/useLogout";

function MiniProfile() {
    const {auth} = useAuth();
    const {logout, loading} = useLogout();

    const handleLogout = async (e: React.MouseEvent) => {
        e.preventDefault()
        await logout();
    }

    return (
        <div className="mini-profile">
            <h1>你好，<span className="mini-profile-username">{auth?.username || "游客"}</span>！</h1>
            {!auth && <Link to={"/login"}>注册/登录</Link>}
            {auth && 
            <button className="logout-button" onClick={handleLogout} disabled={loading}>
                退出登录
            </button>}
        </div>
    );
}


export default MiniProfile;