<template>
  <div class="register-container">
    <div class="platform-title">
      <h1>OneGo</h1>
    </div>

    <div class="register-form-wrapper">
      <h2 class="register-title">用户注册</h2>

      <el-form
        ref="registerFormRef"
        :model="registerForm"
        :rules="registerRules"
        class="register-form"
        label-position="top"
      >
        <el-form-item label="用户名" prop="username">
          <el-input
            v-model="registerForm.username"
            placeholder="请输入用户名（3-50个字符）"
            prefix-icon="el-icon-user"
            autocomplete="username"
          />
        </el-form-item>

        <el-form-item label="密码" prop="password">
          <el-input
            v-model="registerForm.password"
            type="password"
            placeholder="请输入密码（6-255个字符）"
            prefix-icon="el-icon-lock"
            show-password
            autocomplete="new-password"
          />
        </el-form-item>

        <el-form-item label="确认密码" prop="confirmPassword">
          <el-input
            v-model="registerForm.confirmPassword"
            type="password"
            placeholder="请再次输入密码"
            prefix-icon="el-icon-lock"
            show-password
            autocomplete="new-password"
          />
        </el-form-item>

        <el-form-item label="昵称（可选）" prop="nickname">
          <el-input
            v-model="registerForm.nickname"
            placeholder="请输入昵称"
            prefix-icon="el-icon-user"
          />
        </el-form-item>

        <el-form-item label="邮箱（可选）" prop="email">
          <el-input
            v-model="registerForm.email"
            placeholder="请输入邮箱"
            prefix-icon="el-icon-message"
          />
        </el-form-item>

        <el-form-item>
          <el-button
            type="primary"
            class="register-button"
            :loading="loading"
            @click="handleRegister"
            :disabled="loading"
          >
            {{ loading ? "注册中..." : "注册" }}
          </el-button>
        </el-form-item>

        <div class="form-footer">
          <span>已有账号？</span>
          <el-link type="primary" underline="never" @click="goToLogin">
            立即登录
          </el-link>
        </div>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from "vue";
import { type FormInstance, type FormRules } from "element-plus";
import { useRouter } from "vue-router";
import { useAuth } from "@/utils/auth";

const router = useRouter();
const { register } = useAuth();

const registerFormRef = ref<FormInstance>();
const loading = ref(false);

const registerForm = reactive({
  username: "",
  password: "",
  confirmPassword: "",
  nickname: "",
  email: "",
});

const validateConfirmPassword = (
  _rule: unknown,
  value: string,
  callback: (error?: Error) => void,
) => {
  if (value !== registerForm.password) {
    callback(new Error("两次输入的密码不一致"));
  } else {
    callback();
  }
};

const registerRules = reactive<FormRules>({
  username: [
    { required: true, message: "请输入用户名", trigger: "blur" },
    {
      min: 3,
      max: 50,
      message: "用户名长度应在3-50个字符之间",
      trigger: "blur",
    },
  ],
  password: [
    { required: true, message: "请输入密码", trigger: "blur" },
    {
      min: 6,
      max: 255,
      message: "密码长度应在6-255个字符之间",
      trigger: "blur",
    },
  ],
  confirmPassword: [
    { required: true, message: "请再次输入密码", trigger: "blur" },
    { validator: validateConfirmPassword, trigger: "blur" },
  ],
  nickname: [
    { max: 100, message: "昵称长度不能超过100个字符", trigger: "blur" },
  ],
  email: [{ type: "email", message: "请输入有效的邮箱地址", trigger: "blur" }],
});

const handleRegister = async () => {
  if (!registerFormRef.value) return;

  try {
    await registerFormRef.value.validate();
    loading.value = true;

    const success = await register({
      username: registerForm.username,
      password: registerForm.password,
      nickname: registerForm.nickname || undefined,
      email: registerForm.email || undefined,
    });

    if (success) {
      loading.value = false;
    }
  } catch {
    loading.value = false;
  }
};

const goToLogin = () => {
  router.push("/");
};
</script>

<style lang="scss" scoped>
.register-container {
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

.register-form-wrapper {
  position: relative;
  z-index: 1;
  background: white;
  border-radius: 16px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2);
  padding: 40px;
  width: 100%;
  max-width: 450px;
  backdrop-filter: blur(10px);

  .register-title {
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

  .register-form {
    .register-button {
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

  .register-form-wrapper {
    padding: 30px 20px;
    max-width: 100%;
    margin-top: 20px;

    .register-title {
      font-size: 20px;
    }
  }
}

@media (max-width: 480px) {
  .register-container {
    padding: 15px;
  }

  .platform-title {
    margin-bottom: 30px;

    h1 {
      font-size: 24px;
    }
  }

  .register-form-wrapper {
    padding: 25px 15px;
    border-radius: 12px;

    .register-button {
      height: 44px;
      font-size: 15px;
    }
  }
}
</style>
