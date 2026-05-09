<template>
  <div class="index-container">
    <div class="hero-section">
      <div class="hero-content">
        <h1 class="hero-title">OneGo</h1>
        <p class="hero-subtitle">一个简洁高效的一站式解决方案</p>
        <div class="hero-buttons">
          <el-button type="primary" size="large" @click="goToLogin">登录</el-button>
          <el-button size="large" @click="goToRegister">注册</el-button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from "vue-router";

defineOptions({
  name: "IndexPage",
});

const router = useRouter();

const goToLogin = () => {
  router.push("/login");
};

const goToRegister = () => {
  router.push("/register");
};
</script>

<style lang="scss" scoped>
.index-container {
  min-height: 100vh;
  background: #151b20;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
}

.hero-section {
  text-align: center;
  color: white;
}

.hero-title {
  font-size: 72px;
  font-weight: 700;
  margin: 0 0 20px 0;
  text-shadow: 0 2px 20px rgba(0, 0, 0, 0.3);
  animation: glow 2s ease-in-out infinite alternate;
}

.hero-subtitle {
  font-size: 24px;
  color: rgba(255, 255, 255, 0.8);
  margin: 0 0 40px 0;
}

.hero-buttons {
  display: flex;
  gap: 20px;
  justify-content: center;
}

@keyframes glow {
  from {
    text-shadow:
      0 2px 20px rgba(0, 0, 0, 0.3),
      0 0 20px rgba(255, 255, 255, 0.3);
  }
  to {
    text-shadow:
      0 2px 20px rgba(0, 0, 0, 0.3),
      0 0 40px rgba(255, 255, 255, 0.5);
  }
}
</style>