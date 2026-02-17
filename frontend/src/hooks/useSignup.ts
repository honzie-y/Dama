import { useState } from "react"
import axiosClient from "../config/axiosConfig"
import toast from "react-hot-toast";

const useSignup = () => {
    const [loading, setLoading] = useState(false);
    
    const signup = async (email: string, username: string, password: string) => {
        setLoading(true);

        try {
            const payload = {
                email,
                username,
                password,
                role: "USER"
            }
            const response = await axiosClient.post("/register", payload);
            if(response.data.error) {
                throw new Error(response.data.error);
            }
            toast.success("注册成功，请登录！");
            return true;
        } catch (error) {
            toast.error("注册失败，请重试。");
            return false;
        } finally {
            setLoading(false);
        }
    }

    return { signup, loading };
}

export default useSignup;


export function handleInputErrors(email: string, username: string, password: string, confirmPasword: string) {
    if (!email || !username || !password || !confirmPasword) {
        return false;
    }

    if (password !== confirmPasword) {
        return false;
    }

    if (!validatePassword(password)) {
        return false;
    }

    if (username.length < 2 || username.length > 20) {
        return false;
    }

    return true;
}


export function validatePassword(password: string) {
    const passwordRegex = /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]).{8,}$/;

    if (!passwordRegex.test(password)) {
        return false;
    }

    return true;
}