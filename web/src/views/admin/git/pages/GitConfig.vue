<template>
  <el-card class="config-card">
    <template #header>
      <div class="card-header">
        <span>Git 配置</span>
      </div>
    </template>
    <el-form 
      ref="formRef"
      :model="config" 
      :rules="rules"
      label-width="120px"
    >
      <el-form-item label="仓库地址" prop="repoUrl">
        <el-input v-model="config.repoUrl" placeholder="请输入Git仓库地址" />
      </el-form-item>
      <el-form-item label="分支" prop="branch">
        <el-input v-model="config.branch" placeholder="main" />
      </el-form-item>
      <el-form-item label="作者名称" prop="authorName">
        <el-input v-model="config.authorName" placeholder="请输入作者名称" />
      </el-form-item>
      <el-form-item label="作者邮箱" prop="authorEmail">
        <el-input v-model="config.authorEmail" placeholder="请输入作者邮箱" />
      </el-form-item>
      <el-divider content-position="left">SSH 密钥配置</el-divider>
      <el-form-item label="公钥">
        <el-card class="public-key-card">
          <template #header>
            <div class="public-key-header">
              <span>SSH 公钥</span>
              <el-button size="small" type="primary" @click="copyPublicKey">
                <el-icon><DocumentCopy /></el-icon>
                复制
              </el-button>
            </div>
          </template>
          <pre class="public-key-content">{{ displayPublicKey }}</pre>
        </el-card>
        <div class="key-hint">
          <el-text type="info" size="small">
            将以上公钥添加到你的 Git 仓库（如 GitHub、GitLab 等）的部署密钥中
          </el-text>
        </div>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="handleUpdateConfig">更新配置</el-button>
        <el-button @click="handleGenerateSSHKey">
          <el-icon><Refresh /></el-icon>
          重置SSH密钥
        </el-button>
      </el-form-item>
    </el-form>
  </el-card>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, nextTick } from "vue";
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from "element-plus";
import { DocumentCopy, Refresh } from "@element-plus/icons-vue";
import {
  getGitConfigAPI,
  updateGitConfigAPI,
  generateSSHKeyAPI,
} from "@/api/git";
import type { GitConfig } from "@/types/git";

const formRef = ref<FormInstance>();
const config = ref<GitConfig>({
  repoUrl: "",
  privateKey: "",
  publicKey: "",
  branch: "main",
  authorName: "",
  authorEmail: "",
});

const isGeneratingKey = ref(false); // 防止重复生成

const displayPublicKey = computed(() => {
  if (!config.value.publicKey || config.value.publicKey.trim() === '') {
    return '(未生成密钥，请点击下方按钮生成)';
  }
  return config.value.publicKey;
});

const validateEmail = (rule: any, value: string, callback: any) => {
  const emailReg = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  if (!value) {
    callback(new Error('请输入作者邮箱'));
  } else if (!emailReg.test(value)) {
    callback(new Error('请输入正确的邮箱格式'));
  } else {
    callback();
  }
};

const rules = ref<FormRules>({
  repoUrl: [
    { required: true, message: '请输入仓库地址', trigger: 'blur' },
  ],
  authorName: [
    { required: true, message: '请输入作者名称', trigger: 'blur' },
  ],
  authorEmail: [
    { required: true, validator: validateEmail, trigger: 'blur' },
  ],
});

const loadGitConfig = async () => {
  try {
    const res = await getGitConfigAPI();
    config.value = { ...res.config };
    
    // 如果没有公钥且不在生成中，自动生成一个
    if (!config.value.publicKey || config.value.publicKey.trim() === '') {
      if (!isGeneratingKey.value) {
        await autoGenerateSSHKey();
      }
    }
  } catch {
    ElMessage.error("加载配置失败");
  }
};

const autoGenerateSSHKey = async () => {
  isGeneratingKey.value = true;
  try {
    const res = await generateSSHKeyAPI();
    // 直接更新公钥，不再调用 loadGitConfig 避免递归
    if (res && res.publicKey) {
      config.value.publicKey = res.publicKey;
      // 强制更新响应
      await nextTick();
    }
  } catch {
    // 自动生成失败不用提示错误
  } finally {
    isGeneratingKey.value = false;
  }
};

const copyPublicKey = async () => {
  if (!config.value.publicKey || config.value.publicKey.trim() === '') {
    ElMessage.warning("没有公钥可复制，请先生成密钥");
    return;
  }
  
  try {
    await navigator.clipboard.writeText(config.value.publicKey);
    ElMessage.success("公钥已复制到剪贴板");
  } catch {
    ElMessage.error("复制失败，请手动选择并复制");
  }
};

const handleUpdateConfig = async () => {
  if (!formRef.value) return;
  try {
    await formRef.value.validate();
    await updateGitConfigAPI({
      repoUrl: config.value.repoUrl,
      branch: config.value.branch,
      authorName: config.value.authorName,
      authorEmail: config.value.authorEmail,
    });
    ElMessage.success("更新成功");
  } catch (error: any) {
    if (error !== false) {
      ElMessage.error("更新失败");
    }
  }
};

const handleGenerateSSHKey = async () => {
  try {
    await ElMessageBox.confirm("重置SSH密钥会覆盖现有密钥，确定继续吗？\n\n重置后你需要将新的公钥重新添加到Git仓库中。", "提示", {
      confirmButtonText: "确定重置",
      cancelButtonText: "取消",
      type: "warning",
    });
    const res = await generateSSHKeyAPI();
    if (res && res.publicKey) {
      config.value.publicKey = res.publicKey;
      // 强制更新响应
      await nextTick();
    }
    ElMessage.success("SSH密钥重置成功，请将新公钥添加到Git仓库");
  } catch (error: unknown) {
    if (error !== "cancel") {
      ElMessage.error("重置失败");
    }
  }
};

onMounted(() => {
  loadGitConfig();
});
</script>

<style scoped>
.config-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.public-key-card {
  width: 100%;
}

.public-key-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.public-key-content {
  white-space: pre-wrap;
  word-break: break-all;
  margin: 0;
  padding: 10px;
  background: #f5f7fa;
  border-radius: 4px;
  font-family: 'Courier New', Courier, monospace;
  font-size: 13px;
  line-height: 1.5;
  color: #303133;
}

.key-hint {
  margin-top: 10px;
}
</style>
