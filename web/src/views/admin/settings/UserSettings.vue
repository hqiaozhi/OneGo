<template>
  <div class="user-settings">
    <div class="header">
      <h2>用户设置</h2>
    </div>

    <el-card>
      <el-form :model="form" label-width="120px">
        <el-form-item label="主题">
          <el-radio-group v-model="form.theme">
            <el-radio label="dark">深色</el-radio>
            <el-radio label="light">浅色</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="视图模式">
          <el-radio-group v-model="form.viewMode">
            <el-radio label="grid">网格</el-radio>
            <el-radio label="list">列表</el-radio>
            <el-radio label="card">卡片</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSubmit">保存设置</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import { ElMessage } from "element-plus";
import { getUserSettingsAPI, updateUserSettingsAPI } from "@/api/userSettings";

const form = ref({
  theme: "dark",
  viewMode: "grid",
});

const loadSettings = async () => {
  try {
    const res = await getUserSettingsAPI();
    form.value = {
      theme: res.settings.theme,
      viewMode: res.settings.viewMode,
    };
  } catch {
    ElMessage.error("加载设置失败");
  }
};

const handleSubmit = async () => {
  try {
    await updateUserSettingsAPI(form.value);
    ElMessage.success("保存成功");
  } catch {
    ElMessage.error("保存失败");
  }
};

onMounted(() => {
  loadSettings();
});
</script>

<style scoped>
.user-settings {
  padding: 20px;
}

.header {
  margin-bottom: 20px;
}
</style>
