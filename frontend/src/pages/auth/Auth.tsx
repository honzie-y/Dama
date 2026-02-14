import { useNavigate } from "react-router";
import BackButton from "../../components/BackButton";
import { useState } from "react";

function Auth() {

    const navigate = useNavigate();
    const [signup, setSignup] = useState(true);

    return <main className="auth-main">
        <BackButton onClick={() => navigate("/")} name="返回首页"/>
        <div className="auth-container">
            {signup ?
            <form action="" className="auth-form">
                <h1>注册账号</h1>

                <div className="auth-input">
                    <label htmlFor="email">邮箱</label>
                    <input type="email" id="email" name="email" placeholder="you@example.com" required/>
                </div>

                <div className="auth-input">
                    <label htmlFor="password">密码</label>
                    <input type="password" id="password" name="password" placeholder="输入密码" required/>
                </div>

                <div className="auth-input">
                    <label htmlFor="confirm-password">确认密码</label>
                    <input type="password" id="confirm-password" name="confirm-password" placeholder="确认密码" required/>
                </div>

                <button type="submit" disabled>注册</button>

                <p>已经是注册玩家？<span onClick={() => setSignup(false)}>登录账号</span></p>
            </form> :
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

                <p>还不是注册玩家？<span onClick={() => setSignup(true)}>注册账号</span></p>
            </form>}
        </div>
    </main>;
}

export default Auth;