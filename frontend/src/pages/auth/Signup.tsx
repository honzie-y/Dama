import { Link, useNavigate } from "react-router";
import BackButton from "../../components/BackButton";
import { useState } from "react";
import useSignup, { handleInputErrors, validatePassword } from "../../hooks/useSignup";

function Signup() {

    const navigate = useNavigate();
    const [email, setEmail] = useState("");
    const [isEmailValid, setIsEmailValid] = useState(false);
    const [username, setUsername] = useState("");
    const [password, setPassword] = useState("");
    const [confirmPassword, setConfirmPassword] = useState("");
    const {signup, loading} = useSignup();

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        const result = await signup(email, username, password);
        if (result) {
            navigate("/login");
        }
    }
    

    return <main className="auth-main">
        <BackButton onClick={() => navigate("/")} name="返回首页"/>
        <div className="auth-container">
            <form action="" className="auth-form" onSubmit={handleSubmit}>
                <h1>注册账号</h1>

                <div className="auth-input">
                    <label htmlFor="email">邮箱</label>
                    <input type="email" id="email" name="email" 
                        placeholder="you@example.com" required value={email} 
                        onChange={(e) => {setEmail(e.target.value); 
                        setIsEmailValid(e.target.checkValidity())}}
                    />
                    <label htmlFor="email" className="auth-error-message">{email && !isEmailValid && "请输入有效的邮箱地址"}</label>
                </div>

                <div className="auth-input">
                    <label htmlFor="username">用户名</label>
                    <input type="text" id="username" name="username" 
                        placeholder="输入用户名" value={username} 
                        onChange={(e) => setUsername(e.target.value)} required
                    />
                    <label htmlFor="username" className="auth-error-message">
                        {username && username.length < 2 && "用户名长度不能少于2个字符"}
                        {username && username.length > 20 && "用户名长度不能超过20个字符"}
                    </label>
                </div>

                <div className="auth-input">
                    <label htmlFor="password">密码</label>
                    <input type="password" id="password" name="password" 
                        placeholder="输入密码" value={password} 
                        onChange={(e) => setPassword(e.target.value)} required
                    />
                    <label htmlFor="password" className="auth-error-message">
                        {password && !validatePassword(password) && 
                        "密码必须包含至少8个字符，且包含大写字母、小写字母、数字和特殊字符"}
                    </label>
                </div>

                <div className="auth-input">
                    <label htmlFor="confirm-password">确认密码</label>
                    <input type="password" id="confirm-password" name="confirm-password" 
                        placeholder="确认密码" value={confirmPassword} 
                        onChange={(e) => setConfirmPassword(e.target.value)} required
                    />
                    <label htmlFor="confirm-password" className="auth-error-message">
                        {confirmPassword && password !== confirmPassword && "两次输入的密码不一致"}
                    </label>
                </div>

                <button type="submit" 
                    disabled={!isEmailValid || 
                    !handleInputErrors(email, username, password, confirmPassword) || loading}
                > 
                    {loading ? <span className="spinner"></span> : "注册"}
                </button>

                <p>已经是注册玩家？<Link to={"/login"}>登录账号</Link></p>
            </form>
        </div>
    </main>;
}

export default Signup;