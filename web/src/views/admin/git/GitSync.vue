<template>
  <div class="git-sync">
    <div class="header">
      <h2>Git 同步</h2>
    </div>

    <el-row :gutter="20" class="nav-container" v-if="activeTab">
      <el-tabs v-model="activeTab" type="card" class="nav-tabs">
        <el-tab-pane label="同步状态" name="status" />
        <el-tab-pane label="Git 配置" name="config" />
        <el-tab-pane label="提交历史" name="history" />
      </el-tabs>
    </el-row>

    <el-row :gutter="20" class="content-container" v-if="activeTab">
      <el-col :span="24">
        <SyncStatus
          v-if="activeTab === 'status'"
          ref="statusRef"
          @sync-success="handleSyncSuccess"
        />
        <GitConfig
          v-if="activeTab === 'config'"
          ref="configRef"
        />
        <CommitHistory
          v-if="activeTab === 'history'"
          ref="historyRef"
          @rollback-success="handleRollbackSuccess"
        />
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from "vue";
import SyncStatus from "./pages/SyncStatus.vue";
import GitConfig from "./pages/GitConfig.vue";
import CommitHistory from "./pages/CommitHistory.vue";

const STORAGE_KEY = "git_sync_active_tab";
const activeTab = ref<string>(""); // 初始为空，避免跳动
const statusRef = ref<InstanceType<typeof SyncStatus>>();
const historyRef = ref<InstanceType<typeof CommitHistory>>();

// 从 localStorage 恢复标签页状态
const restoreTabState = () => {
  const saved = localStorage.getItem(STORAGE_KEY);
  if (saved && ["status", "config", "history"].includes(saved)) {
    activeTab.value = saved;
  } else {
    // 只有当没有保存的状态时，才使用默认值
    activeTab.value = "status";
  }
};

// 保存标签页状态到 localStorage
const saveTabState = () => {
  if (activeTab.value) { // 只有当标签页有值时才保存
    localStorage.setItem(STORAGE_KEY, activeTab.value);
  }
};

// 监听标签页变化并保存
watch(activeTab, saveTabState);

// 页面加载时恢复状态
onMounted(() => {
  restoreTabState();
});

const handleSyncSuccess = () => {
  if (historyRef.value && typeof historyRef.value.loadGitHistory) {
    historyRef.value.loadGitHistory();
  }
};

const handleRollbackSuccess = () => {
  if (statusRef.value && typeof statusRef.value.loadGitStatus) {
    statusRef.value.loadGitStatus();
  }
};
</script>

<style scoped>
.git-sync {
  padding: 20px;
}

.header {
  margin-bottom: 20px;
}

.nav-container {
  margin-bottom: 20px;
}

.nav-tabs {
  width: 100%;
}

.content-container {
  margin-top: 20px;
}
</style>
