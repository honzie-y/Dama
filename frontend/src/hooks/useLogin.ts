import { useState } from "react";
import { useAuth } from "../context/AuthContext";
import axiosClient from "../config/axiosConfig";
import toast from "react-hot-toast";

const useLogin = () => {
    const [loading, setLoading] = useState(false);
    const { setAuth } = useAuth();


    const login = async (email: string, password: string) => {
        setLoading(true);

        try {
            const response = await axiosClient.post("/login", { email, password});
            if(response.data.error) {
                throw new Error(response.data.error);
            }
            setAuth(response.data);
            return true;
        } catch(error) {
            toast.error("登录失败，请检查邮箱和密码是否正确。");
            return false;
        } finally {
            setLoading(false);
        }
    }

    return { login, loading };
}

export default useLogin;