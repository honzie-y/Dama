import { Link, useNavigate } from "react-router";
import BackButton from "../../components/BackButton";

function Login() {
    const navigate = useNavigate();

    return <main className="auth-main">
        <BackButton onClick={() => navigate("/")} name="返回首页"/>
        <div className="auth-container">
            <form action="" className="auth-form">
                <h1>登录账号</h1>

                <div className="auth-input">
                    <label htmlFor="email">邮箱</label>
                    <input type="email" id="email" name="email" placeholder="you@example.com" required/>
                </div>

                <div className="auth-input">
                    <label htmlFor="password">密码</label>
                    <input type="password" id="password" name="password" placeholder="请输入密码" required/>
                </div>

                <button type="submit" disabled>登录</button>

                <p>还不是注册玩家？<Link to={"/signup"}>注册账号</Link></p>
            </form>
        </div>
    </main>;
}

export default Login;