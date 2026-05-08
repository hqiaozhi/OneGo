import { useRouter } from "vue-router";
import { useUserStore } from "@/stores/user";
import { ElMessage } from "element-plus";
import { loginAPI, logoutAPI, registerAPI, getMyInfoAPI } from "@/api/user";
import { verifyTotpCodeAPI } from "@/api/totp";
import { setAuthToken } from "@/api/request";
import type { UserInfo } from "@/types/user";

export function useAuth() {
  const router = useRouter();
  const userStore = useUserStore();

  const login = async (username: string, password: string) => {
    const response = await loginAPI({ username, password });

    if (response.is_totp_needed) {
      return {
        is_totp_needed: true,
        accessToken: response.accessToken,
        username: response.username,
      };
    }

    const userInfo: UserInfo = {
      id: 0,
      username: response.username,
      is_admin: response.is_admin,
    };

    userStore.setUserInfo({
      accessToken: response.accessToken,
      accessExpire: response.accessExpire,
      userInfo,
    });

    ElMessage.success("登录成功");
    return response;
  };

  const verifyTotpAndLogin = async (
    accessToken: string,
    totpCode: string,
  ): Promise<boolean> => {
    try {
      setAuthToken(accessToken);
      const verifyResponse = await verifyTotpCodeAPI({ code: totpCode });

      if (!verifyResponse.verified) {
        ElMessage.error("验证码错误");
        return false;
      }

      const myInfoResponse = await getMyInfoAPI();

      const userInfo: UserInfo = {
        id: myInfoResponse.id,
        username: myInfoResponse.username,
        nickname: myInfoResponse.nickname,
        email: myInfoResponse.email,
        is_admin: myInfoResponse.is_admin,
        two_factor_enabled: myInfoResponse.two_factor_enabled,
        created_at: myInfoResponse.created_at,
      };

      userStore.setUserInfo({
        accessToken: verifyResponse.accessToken ?? accessToken,
        accessExpire: 0,
        userInfo,
      });

      ElMessage.success("登录成功");
      return true;
    } catch {
      setAuthToken(null);
      return false;
    }
  };

  const logout = async () => {
    try {
      await logoutAPI();
    } catch {
    } finally {
      userStore.logout();
      router.push("/");
    }
  };

  const isLoggedIn = () => {
    return !!userStore.token;
  };

  const register = async (data: {
    username: string;
    password: string;
    nickname?: string;
    email?: string;
  }) => {
    try {
      await registerAPI(data);
      ElMessage.success("注册成功，请登录");
      router.push("/");
      return true;
    } catch {
      ElMessage.error({
        message: "注册失败，请稍后重试",
        duration: 1000,
      });
      return false;
    }
  };

  return {
    login,
    verifyTotpAndLogin,
    logout,
    isLoggedIn,
    register,
  };
}
