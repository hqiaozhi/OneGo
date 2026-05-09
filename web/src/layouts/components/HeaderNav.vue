<template>
  <div class="header-nav">
    <div class="header-left">
      <div class="menu-toggle" @click="toggleSidebar">
        <el-icon>
          <Expand v-if="isSidebarCollapsed" />
          <Fold v-else />
        </el-icon>
      </div>
      <el-tooltip content="主页" placement="bottom">
        <div class="home-button" @click="goToHome">
          <el-icon>
            <Promotion />
          </el-icon>
        </div>
      </el-tooltip>
    </div>

    <div class="header-right">
      <UserMenu />
    </div>
  </div>
</template>

<script setup lang="ts">
import { Fold, Expand, Promotion } from "@element-plus/icons-vue";
import { useRouter } from "vue-router";
import UserMenu from "@/components/common/UserMenu.vue";

interface Props {
  isSidebarCollapsed?: boolean;
}

withDefaults(defineProps<Props>(), {
  isSidebarCollapsed: false,
});

const emit = defineEmits<{
  (e: "toggle-sidebar"): void;
}>();

const router = useRouter();

const toggleSidebar = () => {
  emit("toggle-sidebar");
};

const goToHome = () => {
  router.push("/");
};
</script>

<style scoped lang="scss">
.header-nav {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 38px;
  background-color: #121213;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);

  .header-left {
    display: flex;
    align-items: center;
    gap: 16px;

    .menu-toggle,
    .home-button {
      display: flex;
      align-items: center;
      justify-content: center;
      width: 40px;
      height: 40px;
      cursor: pointer;
      transition: background-color 0.2s;
      border-radius: 4px;
      color: #ffffff;

      &:hover {
        background-color: #181818;
      }
    }

    .cluster-selector,
    .namespace-selector {
      display: flex;
      align-items: center;
      gap: 8px;

      .selector-label {
        color: #ffffff;
        font-size: 13px;
        white-space: nowrap;
      }

      :deep(.el-input__wrapper) {
        background-color: #181818;
        border-color: #333;
        box-shadow: none;

        &:hover {
          border-color: #409eff;
        }
      }

      :deep(.el-input__inner) {
        color: #ffffff;

        &::placeholder {
          color: #999;
        }
      }
    }
  }

  .header-right {
    display: flex;
    align-items: center;
    gap: 16px;
  }
}
</style>
