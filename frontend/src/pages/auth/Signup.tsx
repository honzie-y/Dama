import { Link, useNavigate } from "react-router";
import BackButton from "../../components/BackButton";
import { useState } from "react";

function Signup() {

    const navigate = useNavigate();
    const [email, setEmail] = useState("");
    const [username, setUsername] = useState("");
    const [password, setPassword] = useState("");
    const [confirmPassword, setConfirmPassword] = useState("");

    return <main className="auth-main">
        <BackButton onClick={() => navigate("/")} name="返回首页"/>
        <div className="auth-container">
            <form action="" className="auth-form">
                <h1>注册账号</h1>

                <div className="auth-input">
                    <label htmlFor="email">邮箱</label>
                    <input type="email" id="email" name="email" placeholder="you@example.com" required value={email} onChange={(e) => setEmail(e.target.value)}/>
                </div>

                <div className="auth-input">
                    <label htmlFor="username">用户名</label>
                    <input type="text" id="username" name="username" placeholder="输入用户名" value={username} onChange={(e) => setUsername(e.target.value)} required/>
                </div>

                <div className="auth-input">
                    <label htmlFor="password">密码</label>
                    <input type="password" id="password" name="password" placeholder="输入密码" value={password} onChange={(e) => setPassword(e.target.value)} required/>
                </div>

                <div className="auth-input">
                    <label htmlFor="confirm-password">确认密码</label>
                    <input type="password" id="confirm-password" name="confirm-password" placeholder="确认密码" value={confirmPassword} onChange={(e) => setConfirmPassword(e.target.value)} required/>
                </div>

                <button type="submit" disabled={email && username && password && confirmPassword && password === confirmPassword ? false : true}>注册</button>

                <p>已经是注册玩家？<Link to={"/login"}>登录账号</Link></p>
            </form>
        </div>
    </main>;
}

export default Signup;