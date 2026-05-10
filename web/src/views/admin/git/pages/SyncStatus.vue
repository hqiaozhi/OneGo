<template>
  <el-card class="status-card">
    <div class="status">
      <p>同步状态: {{ gitStatus.synced ? "已同步" : "未同步" }}</p>
      <p>状态信息: {{ gitStatus.status }}</p>
      <p>最后同步: {{ gitStatus.lastSync || "从未同步" }}</p>
    </div>
    <el-button type="primary" @click="handleSync" :loading="syncing"
      >手动同步</el-button
    >
    <el-button @click="loadGitStatus">刷新状态</el-button>
  </el-card>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import { ElMessage } from "element-plus";
import { gitSyncAPI, getGitStatusAPI } from "@/api/git";
import type { GitStatus } from "@/types/git";

const emit = defineEmits<{
  (e: "sync-success"): void;
}>();

const gitStatus = ref<GitStatus>({
  synced: false,
  status: "",
  lastSync: "",
});

const syncing = ref(false);

const loadGitStatus = async () => {
  try {
    gitStatus.value = await getGitStatusAPI();
  } catch {
    ElMessage.error("加载状态失败");
  }
};

const handleSync = async () => {
  syncing.value = true;
  try {
    await gitSyncAPI();
    ElMessage.success("同步成功");
    await loadGitStatus();
    emit("sync-success");
  } catch {
    ElMessage.error("同步失败");
  } finally {
    syncing.value = false;
  }
};

onMounted(() => {
  loadGitStatus();
});

defineExpose({
  loadGitStatus,
});
</script>

<style scoped>
.status-card {
  margin-bottom: 20px;
}

.status {
  margin-bottom: 20px;
}

.status p {
  margin: 8px 0;
}
</style>
