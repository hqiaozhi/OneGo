<template>
  <el-card class="history-card">
    <div class="card-header">
      <el-button size="small" @click="loadGitHistory">刷新</el-button>
    </div>
    <el-table :data="history" style="width: 100%">
      <el-table-column prop="hash" label="Hash" width="100">
        <template #default="{ row }">
          <span>{{ row.hash.slice(0, 8) }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="message" label="信息" />
      <el-table-column prop="author" label="作者" width="250" />
      <el-table-column prop="time" label="时间" width="180" />
      <el-table-column label="操作" width="100">
        <template #default="{ row }">
          <el-button size="small" @click="handleRollback(row)">回滚</el-button>
        </template>
      </el-table-column>
    </el-table>
  </el-card>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { getGitHistoryAPI, gitRollbackAPI } from "@/api/git";
import type { CommitInfo } from "@/types/git";

const emit = defineEmits<{
  (e: "rollback-success"): void;
}>();

const history = ref<CommitInfo[]>([]);

const loadGitHistory = async () => {
  try {
    const res = await getGitHistoryAPI(10);
    history.value = res.list;
  } catch {
    ElMessage.error("加载历史失败");
  }
};

const handleRollback = async (row: CommitInfo) => {
  try {
    await ElMessageBox.confirm(`确定要回滚到 ${row.hash} 吗？`, "提示", {
      confirmButtonText: "确定",
      cancelButtonText: "取消",
      type: "warning",
    });
    await gitRollbackAPI({ hash: row.hash });
    ElMessage.success("回滚成功");
    await loadGitHistory();
    emit("rollback-success");
  } catch (error: unknown) {
    if (error !== "cancel") {
      ElMessage.error("回滚失败");
    }
  }
};

onMounted(() => {
  loadGitHistory();
});

defineExpose({
  loadGitHistory,
});
</script>

<style scoped>
.history-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  margin-bottom: 16px;
}
</style>
