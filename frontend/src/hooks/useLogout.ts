import { useState } from "react";
import { useAuth } from "../context/AuthContext";
import axiosClient from "../config/axiosConfig";
import toast from "react-hot-toast";

const useLogout = () => {
    const [loading, setLoading] = useState(false);
    const { setAuth } = useAuth();
    
    const logout = async () => {
        setLoading(true);
        try {
            const response = await axiosClient.post("/logout");
            if(response.data.error) {
                throw new Error(response.data.error);
            }
            setAuth(null);
        } catch (error) {
            toast.error("退出登录失败。")
        } finally {
            setLoading(false);
        }
    }

    return { logout, loading }
}

export default useLogout;