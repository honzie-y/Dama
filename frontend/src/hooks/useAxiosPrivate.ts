import axios, { AxiosError, type InternalAxiosRequestConfig } from "axios"
import { useAuth } from "../context/AuthContext"
import { useNavigate } from "react-router";
import toast from "react-hot-toast";
import { useMemo } from "react";

interface CustomAxiosRequestConfig extends InternalAxiosRequestConfig {
    _retry?: boolean;
}

const useAxiosPrivate = () => {

    const navigate = useNavigate();

    const axiosAuth = useMemo(() => {
        const instance = axios.create({
            baseURL: import.meta.env.VITE_API_BASE_URL,
            withCredentials: true,
        });

        const {auth, setAuth} = useAuth();

        let isRefreshing = false;
        let failedQueue: Array<{
            resolve: (value?: unknown) => void;
            reject: (error: Error) => void;
        }> = [];

        const processQueue = (error: Error | null, response = null) => {
            failedQueue.forEach(({resolve, reject}) => {
                if(error) {
                    reject(error);
                } else {
                    resolve();
                }
            })
            failedQueue = []
        };

        instance.interceptors.response.use(
            response => response,
            async (error: AxiosError) => {
                const originalRequest = error.config as CustomAxiosRequestConfig;

                if(originalRequest.url?.includes("/refresh") && error.response?.status == 401) {
                    return Promise.reject(error);
                }

                if(error.response && error.response.status == 401 && !originalRequest._retry) {
                    if(isRefreshing) {
                        return new Promise((resolve, reject) => {
                            failedQueue.push({resolve, reject});
                        }).then(() => axiosAuth(originalRequest))
                        .catch(err => Promise.reject(err));
                    }
                

                    originalRequest._retry = true;
                    isRefreshing = true;

                    try {
                        await instance.post("/refresh");
                        processQueue(null);
                        return instance(originalRequest);
                    } catch (refreshError) {
                        processQueue(refreshError as Error);
                        localStorage.removeItem("user");
                        setAuth(null);
                        toast.error("登录失效，请重新登录。");
                        navigate("/login");
                        throw refreshError;
                    } finally {
                        isRefreshing = false;
                    }
                }

                return Promise.reject(error);
        });

        return instance;
    }, []);

    return axiosAuth;
}

export default useAxiosPrivate;