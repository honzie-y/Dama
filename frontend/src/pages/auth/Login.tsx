import { Link, useNavigate } from "react-router";
import BackButton from "../../components/BackButton";
import { useState } from "react";
import useLogin from "../../hooks/useLogin";

function Login() {
    const navigate = useNavigate();
    const [email, setEmail] = useState("");
    const [password, setPassword] = useState("");
    const [isEmailValid, setIsEmailValid] = useState(false);
    const { login, loading } = useLogin();

    const handleLogin = async (e: React.FormEvent) => {
        e.preventDefault();
        const result = await login(email, password);
        if(result) {
            navigate("/");
        }
    }

    return <main className="auth-main">
        <BackButton onClick={() => navigate("/")} name="返回首页"/>
        <div className="auth-container">
            <form action="" className="auth-form" onSubmit={handleLogin}>
                <h1>登录账号</h1>

                <div className="auth-input">
                    <label htmlFor="email">邮箱</label>
                    <input type="email" id="email" name="email" 
                        placeholder="you@example.com" value={email} 
                        onChange={(e) => {setEmail(e.target.value); setIsEmailValid(e.target.checkValidity())}}
                        required
                    />
                    <label htmlFor="email" className="auth-error-message">{email && !isEmailValid && "请输入有效的邮箱地址"}</label>
                </div>

                <div className="auth-input">
                    <label htmlFor="password">密码</label>
                    <input type="password" id="password" name="password" 
                        placeholder="请输入密码" value={password}
                        onChange={(e) => setPassword(e.target.value)}
                        required
                    />
                    <label htmlFor="password" className="auth-error-message">
                        {isEmailValid && !password && 
                        "密码不能为空"}
                    </label>
                </div>

                <button type="submit" disabled={!isEmailValid || !password || loading}>
                    {loading ? <span className="spinner"/> : "登录"}
                </button>

                <p>还不是注册玩家？<Link to={"/signup"}>注册账号</Link></p>
            </form>
        </div>
    </main>;
}

export default Login;