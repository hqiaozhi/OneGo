<template>
  <div class="theme-toggle" :class="{ 'theme-light': isLightTheme }">
    <el-button
      :icon="isDark ? Sunny : Moon"
      circle
      @click="toggleTheme"
      class="theme-btn"
    />
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { Sunny, Moon } from "@element-plus/icons-vue";
import { useIndexSettingsStore } from "@/stores/indexSettings";

const props = defineProps<{
  isLightTheme?: boolean;
}>();

const indexSettings = useIndexSettingsStore();

const isDark = computed(() => indexSettings.theme === "dark");
const isLightTheme = computed(() => props.isLightTheme || !isDark.value);

const toggleTheme = () => {
  indexSettings.setTheme(isDark.value ? "light" : "dark");
};
</script>

<style lang="scss" scoped>
.theme-toggle {
  display: flex;
  align-items: center;
}

.theme-btn {
  background: rgba(255, 255, 255, 0.15);
  border: none;
  color: white;
  width: 40px;
  height: 40px;
  font-size: 20px;
  
  &:hover {
    background: rgba(255, 255, 255, 0.25);
    color: white;
  }
}

// 亮色主题样式
.theme-toggle.theme-light {
  .theme-btn {
    background: rgba(0, 0, 0, 0.08);
    color: #606266;
    
    &:hover {
      background: rgba(0, 0, 0, 0.12);
      color: #303133;
    }
  }
}
</style>
