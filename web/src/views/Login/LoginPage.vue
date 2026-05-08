<template>
  <div class="login-container">
    <div class="platform-title">
      <h1>OneGo</h1>
    </div>

    <div class="login-form-wrapper">
      <h2 class="login-title">用户登录</h2>

      <el-form
        ref="loginFormRef"
        :model="loginForm"
        :rules="loginRules"
        class="login-form"
        label-position="top"
      >
        <el-form-item label="用户名" prop="username">
          <el-input
            v-model="loginForm.username"
            placeholder="请输入用户名"
            prefix-icon="el-icon-user"
            autocomplete="username"
          />
        </el-form-item>

        <el-form-item label="密码" prop="password">
          <el-input
            v-model="loginForm.password"
            type="password"
            placeholder="请输入密码"
            prefix-icon="el-icon-lock"
            show-password
            autocomplete="current-password"
            :disabled="totpRequired"
          />
        </el-form-item>

        <el-form-item v-if="totpRequired" label="验证码" prop="totpCode">
          <el-input
            v-model="loginForm.totpCode"
            type="text"
            placeholder="请输入6位验证码"
            prefix-icon="el-icon-key"
            maxlength="6"
            autocomplete="one-time-code"
          />
        </el-form-item>

        <el-form-item>
          <div class="form-options">
            <el-checkbox v-model="loginForm.rememberMe">记住我</el-checkbox>
            <el-link
              type="primary"
              underline="never"
              @click="handleForgotPassword"
              class="forgot-password-link"
              >忘记密码?</el-link
            >
          </div>
        </el-form-item>

        <el-form-item>
          <el-button
            type="primary"
            class="login-button"
            :loading="loading"
            @click="handleLogin"
            :disabled="loading"
          >
            {{
              loading
                ? totpRequired
                  ? "验证中..."
                  : "登录中..."
                : totpRequired
                  ? "确认登录"
                  : "登录"
            }}
          </el-button>
        </el-form-item>

        <div class="form-footer">
          <span>还没有账号？</span>
          <el-link type="primary" underline="never" @click="goToRegister">
            立即注册
          </el-link>
        </div>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from "vue";
import {
  ElMessage,
  type FormInstance,
  type FormRules,
  type FormValidateCallback,
} from "element-plus";
import { useRouter } from "vue-router";
import { useAuth } from "@/utils/auth";
import {
  setRememberedLogin,
  getRememberedLogin,
  removeRememberedLogin,
} from "@/utils/storage";

const router = useRouter();
const { login, verifyTotpAndLogin } = useAuth();

const loginFormRef = ref<FormInstance>();
const loading = ref(false);
const totpRequired = ref(false);
let tempToken = "";

const loginForm = reactive({
  username: "",
  password: "",
  rememberMe: false,
  totpCode: "",
});

const validateTotpCode = (
  _rule: unknown,
  value: string,
  callback: FormValidateCallback,
) => {
  if (totpRequired.value && !value) {
    callback(false);
  } else if (totpRequired.value && !/^\d{6}$/.test(value)) {
    callback(false);
  } else {
    callback(true);
  }
};

const loginRules = reactive<FormRules>({
  username: [
    { required: true, message: "请输入用户名", trigger: "blur" },
    {
      min: 3,
      max: 20,
      message: "用户名长度应在3-20个字符之间",
      trigger: "blur",
    },
  ],
  password: [
    { required: true, message: "请输入密码", trigger: "blur" },
    { min: 6, max: 20, message: "密码长度应在6-20个字符之间", trigger: "blur" },
  ],
  totpCode: [{ validator: validateTotpCode, trigger: "blur" }],
});

const handleLogin = async () => {
  if (!loginFormRef.value) return;

  try {
    await loginFormRef.value.validate();
    loading.value = true;

    if (!totpRequired.value) {
      const response = await login(loginForm.username, loginForm.password);

      interface LoginResponse {
        is_totp_needed?: boolean;
        accessToken?: string;
        username?: string;
      }

      if (response && (response as LoginResponse).is_totp_needed) {
        totpRequired.value = true;
        tempToken = (response as LoginResponse).accessToken || "";
        loading.value = false;
        ElMessage.success("请输入TOTP验证码完成二次验证");
      } else {
        loading.value = false;
        if (loginForm.rememberMe) {
          setRememberedLogin(loginForm.username, loginForm.password);
        } else {
          removeRememberedLogin();
        }
        router.push("/admin");
      }
    } else {
      const verifySuccess = await verifyTotpAndLogin(
        tempToken,
        loginForm.totpCode,
      );
      if (!verifySuccess) {
        ElMessage.error("登录失败!");
        setTimeout(() => {
          location.reload();
        }, 1000);
        return;
      }

      if (loginForm.rememberMe) {
        setRememberedLogin(loginForm.username, loginForm.password);
      } else {
        removeRememberedLogin();
      }

      router.push("/admin");
    }
  } catch {
    loading.value = false;
    ElMessage.error("登录失败!");
  }
};

const handleForgotPassword = () => {
  ElMessage.info("忘记密码功能暂未开放");
};

const goToRegister = () => {
  router.push("/register");
};

const initForm = () => {
  const rememberedLogin = getRememberedLogin();
  if (rememberedLogin) {
    loginForm.username = rememberedLogin.username;
    loginForm.password = rememberedLogin.password;
    loginForm.rememberMe = true;
  }
};

initForm();
</script>

<style lang="scss" scoped>
.login-container {
  min-height: 100vh;
  background: #151b20;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 20px;
  position: relative;

  &::before {
    content: "";
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background:
      radial-gradient(circle at 20% 30%, #151b20 0%, transparent 25%),
      radial-gradient(circle at 80% 70%, #151b20 0%, transparent 35%);
    z-index: 0;
  }
}

.platform-title {
  position: relative;
  z-index: 1;
  margin-bottom: 40px;
  display: flex;
  flex-direction: column;
  align-items: center;

  h1 {
    font-size: 36px;
    font-weight: 700;
    color: white;
    text-align: center;
    text-shadow: 0 2px 10px rgba(0, 0, 0, 0.3);
    margin: 0;
    animation: glow 2s ease-in-out infinite alternate;
  }

  @keyframes glow {
    from {
      text-shadow:
        0 2px 10px rgba(0, 0, 0, 0.3),
        0 0 10px rgba(255, 255, 255, 0.4);
    }
    to {
      text-shadow:
        0 2px 10px rgba(0, 0, 0, 0.3),
        0 0 20px rgba(255, 255, 255, 0.6);
    }
  }
}

.login-form-wrapper {
  position: relative;
  z-index: 1;
  background: white;
  border-radius: 16px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2);
  padding: 40px;
  width: 100%;
  max-width: 450px;
  backdrop-filter: blur(10px);

  .login-title {
    font-size: 24px;
    font-weight: 600;
    color: #333;
    text-align: center;
    margin-bottom: 30px;
    position: relative;

    &::after {
      content: "";
      position: absolute;
      bottom: -10px;
      left: 50%;
      transform: translateX(-50%);
      width: 40px;
      height: 4px;
      background: linear-gradient(90deg, #ffffff, #ffffff);
      border-radius: 2px;
    }
  }

  .login-form {
    .form-options {
      display: flex;
      justify-content: space-between;
      align-items: center;
      margin-bottom: 20px;
      width: 100%;
    }

    .forgot-password-link {
      margin-left: auto;
      text-align: right;
      flex-shrink: 0;
    }

    .login-button {
      margin: 0 auto;
      width: 50%;
      height: 48px;
      font-size: 16px;
      font-weight: 500;
      border-radius: 8px;
      background: linear-gradient(90deg, #28d97b, #1ac66e);
      border: none;
      transition: all 0.3s ease;

      &:hover {
        transform: translateY(-2px);
        box-shadow: 0 4px 12px rgba(102, 126, 234, 0.4);
      }

      &:active {
        transform: translateY(0);
      }
    }

    .form-footer {
      text-align: center;
      margin-top: 16px;
      color: #666;
    }
  }
}

@media (max-width: 768px) {
  .platform-title h1 {
    font-size: 28px;
  }

  .login-form-wrapper {
    padding: 30px 20px;
    max-width: 100%;
    margin-top: 20px;

    .login-title {
      font-size: 20px;
    }
  }
}

@media (max-width: 480px) {
  .login-container {
    padding: 15px;
  }

  .platform-title {
    margin-bottom: 30px;

    h1 {
      font-size: 24px;
    }
  }

  .login-form-wrapper {
    padding: 25px 15px;
    border-radius: 12px;

    .login-button {
      height: 44px;
      font-size: 15px;
    }
  }
}
</style>
