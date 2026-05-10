import axios from "axios";
import type { AxiosResponse, AxiosError } from "axios";
import { ElMessage } from "element-plus";
import router from "@/router";
import { useUserStore } from "@/stores/user";
import { refreshTokenAPI } from "./user";

const baseURL =
  import.meta.env.VITE_APP_BASE_API || window.location.origin + "/api/v1";
let formattedBaseURL: string;

if (baseURL.startsWith("http")) {
  formattedBaseURL = baseURL;
} else if (baseURL.startsWith("/")) {
  formattedBaseURL = `${window.location.origin}${baseURL}`;
} else {
  formattedBaseURL = `https://${baseURL}`;
}

export const BASE_API = formattedBaseURL;

const service = axios.create({
  baseURL: formattedBaseURL,
  timeout: 180000,
});

let customToken: string | null = null;
let isRefreshing = false;
let refreshSubscribers: ((token: string) => void)[] = [];

const onTokenRefreshed = (token: string) => {
  refreshSubscribers.forEach((callback) => callback(token));
  refreshSubscribers = [];
};

export const setAuthToken = (token: string | null) => {
  customToken = token;
};

export const getAuthToken = () => {
  return customToken;
};

const checkTokenExpire = async () => {
  const userStore = useUserStore();
  if (!userStore.tokenExpire) return false;

  const now = Math.floor(Date.now() / 1000);
  const expireTime = userStore.tokenExpire;
  const timeLeft = expireTime - now;

  if (timeLeft <= 0) {
    return false;
  }

  if (timeLeft < 300 && !isRefreshing) {
    isRefreshing = true;
    try {
      const res = await refreshTokenAPI();
      userStore.setTokenOnly(res.accessToken, res.accessExpire);
      onTokenRefreshed(res.accessToken);
      isRefreshing = false;
      return true;
    } catch {
      isRefreshing = false;
      return false;
    }
  }

  return true;
};

service.interceptors.request.use(
  async (config) => {
    const userStore = useUserStore();
    const isPublicBookmarkAPI = config.url?.includes("/bookmarks/public");

    if (customToken) {
      config.headers.Authorization = `Bearer ${customToken}`;
    } else if (userStore.token) {
      const isValid = await checkTokenExpire();
      if (isValid) {
        config.headers.Authorization = `Bearer ${userStore.token}`;
      } else if (!isPublicBookmarkAPI) {
        // 只有非公开API才需要强制token
        ElMessage.warning("登录已过期，请重新登录");
        userStore.logout();
        setTimeout(() => {
          router.push("/");
        }, 1500);
        return Promise.reject(new Error("TOKEN_EXPIRED"));
      }
    }

    if (userStore.userInfo?.id) {
      config.headers["X-UID"] = String(userStore.userInfo.id);
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  },
);

const logoutAndRedirect = () => {
  const userStore = useUserStore();
  userStore.logout();
  ElMessage.error("登录已过期，请重新登录");
  setTimeout(() => {
    router.push("/");
  }, 1500);
};

service.interceptors.response.use(
  (response: AxiosResponse) => {
    if (response.status !== 200) {
      if (response.config.url?.includes("/auth/login")) {
        return Promise.reject(new Error(`HTTP_ERROR_${response.status}`));
      }
      return Promise.reject(new Error(`HTTP_ERROR_${response.status}`));
    }

    const { code, message } = response.data;
    const isPublicBookmarkAPI =
      response.config.url?.includes("/bookmarks/public");
    if (code === 401 && !isPublicBookmarkAPI) {
      if (
        !response.config.url?.includes("/auth/login") &&
        !response.config.url?.includes("/totp") &&
        !response.config.url?.includes("/refresh-token")
      ) {
        logoutAndRedirect();
      }
      return Promise.reject(new Error("TOKEN_EXPIRED"));
    }
    if (code !== undefined && code !== 0 && code !== 200) {
      if (response.config.url?.includes("/auth/login")) {
        return Promise.reject(new Error(`BUSINESS_ERROR_${code}`));
      }
      ElMessage.error(message || `请求失败: ${code}`);
      return Promise.reject(new Error(`BUSINESS_ERROR_${code}`));
    }

    return response.data.data !== undefined
      ? response.data.data
      : response.data;
  },
  (error: AxiosError) => {
    if (error.response) {
      const { status, statusText } = error.response;
      const isPublicBookmarkAPI =
        error.config?.url?.includes("/bookmarks/public");
      if (status === 401 && !isPublicBookmarkAPI) {
        if (
          !error.config?.url?.includes("/auth/login") &&
          !error.config?.url?.includes("/totp") &&
          !error.config?.url?.includes("/refresh-token")
        ) {
          logoutAndRedirect();
        }
        return Promise.reject(new Error("TOKEN_EXPIRED"));
      }

      if (
        !error.config?.url?.includes("/auth/login") &&
        !error.config?.url?.includes("/totp")
      ) {
        ElMessage.error(`请求失败: ${statusText} (${status})`);
      }
    } else if (error.request) {
      if (
        !error.config?.url?.includes("/auth/login") &&
        !error.config?.url?.includes("/totp")
      ) {
        console.error("网络连接失败，请检查网络");
      }
    } else {
      if (
        !error.config?.url?.includes("/auth/login") &&
        !error.config?.url?.includes("/totp")
      ) {
        console.error("请求发生未知错误");
      }
    }

    return Promise.reject(error);
  },
);

export default service;
export { baseURL, formattedBaseURL };
