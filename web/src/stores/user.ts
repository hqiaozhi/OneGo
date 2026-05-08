import { defineStore } from "pinia";
import { type UserInfo, type UserState } from "@/types/user";
import { getToken, setToken, removeToken } from "@/utils/storage";

export const useUserStore = defineStore("user", {
  state: (): UserState => ({
    token: getToken() || null,
    tokenExpire: (() => {
      const expire = localStorage.getItem("auth_token_expire");
      return expire ? parseInt(expire, 10) : null;
    })(),
    userInfo: (() => {
      try {
        const storedUserInfo = localStorage.getItem("auth_user_info");
        return storedUserInfo && storedUserInfo !== "undefined"
          ? JSON.parse(storedUserInfo)
          : null;
      } catch {
        return null;
      }
    })(),
  }),
  actions: {
    setUserInfo(data: {
      accessToken: string;
      accessExpire: number;
      userInfo: UserInfo;
    }) {
      this.token = data.accessToken;
      this.tokenExpire = data.accessExpire;
      this.userInfo = data.userInfo;
      setToken(data.accessToken);
      localStorage.setItem("auth_token_expire", String(data.accessExpire));
      localStorage.setItem("auth_user_info", JSON.stringify(data.userInfo));
    },
    setTokenOnly(token: string, expire: number) {
      this.token = token;
      this.tokenExpire = expire;
      setToken(token);
      localStorage.setItem("auth_token_expire", String(expire));
    },
    logout() {
      this.token = null;
      this.tokenExpire = null;
      this.userInfo = null;
      removeToken();
      localStorage.removeItem("auth_token_expire");
      localStorage.removeItem("auth_user_info");
    },
  },
});
