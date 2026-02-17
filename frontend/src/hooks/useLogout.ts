import { useState } from "react";
import { useAuth } from "../context/AuthContext";
import toast from "react-hot-toast";
import useAxiosPrivate from "./useAxiosPrivate";

const useLogout = () => {
    const [loading, setLoading] = useState(false);
    const { setAuth } = useAuth();
    const axiosAuth = useAxiosPrivate();
    
    const logout = async () => {
        setLoading(true);
        try {
            const response = await axiosAuth.post("/logout");
            if(response.data.error) {
                throw new Error(response.data.error);
            }
            setAuth(null);
        } catch (error) {
            toast.error("异常退出登录。")
            setAuth(null);
        } finally {
            setLoading(false);
        }
    }

    return { logout, loading };
}

export default useLogout;