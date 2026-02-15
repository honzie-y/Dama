import { Link } from "react-router";

function Profile() {
    return (
        <div className="mini-profile">
            <h1>你好，<span>游客！</span></h1>
            <Link to={"/signup"}>注册/登录</Link>
        </div>
    );
}


export default Profile;