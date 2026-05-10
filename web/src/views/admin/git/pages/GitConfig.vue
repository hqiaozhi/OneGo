<template>
  <el-card class="config-card">
    <el-form ref="formRef" :model="config" :rules="rules" label-width="120px">
      <el-form-item label="仓库地址" prop="repoUrl">
        <el-input
          v-model="config.repoUrl"
          placeholder="请输入Git仓库地址"
          @input="resetConnectionStatus"
        />
      </el-form-item>
      <el-form-item label="分支" prop="branch">
        <el-input
          v-model="config.branch"
          placeholder="main"
          @input="resetConnectionStatus"
        />
      </el-form-item>
      <el-form-item label="仓库路径" prop="path">
        <el-input
          v-model="config.path"
          placeholder="/"
          @input="resetConnectionStatus"
        />
      </el-form-item>
      <el-form-item label="作者名称" prop="authorName">
        <el-input
          v-model="config.authorName"
          placeholder="请输入作者名称"
          @input="resetConnectionStatus"
        />
      </el-form-item>
      <el-form-item label="作者邮箱" prop="authorEmail">
        <el-input
          v-model="config.authorEmail"
          placeholder="请输入作者邮箱"
          @input="resetConnectionStatus"
        />
      </el-form-item>
      <el-divider content-position="left">SSH 密钥配置</el-divider>
      <el-form-item label="公钥">
        <el-card class="public-key-card">
          <template #header>
            <div class="public-key-header">
              <span>SSH 公钥</span>
              <div>
                <el-button
                  size="small"
                  @click="handleGenerateSSHKey"
                  :loading="isGeneratingKey"
                >
                  <el-icon><Refresh /></el-icon>
                  重置SSH密钥
                </el-button>
                <el-button size="small" type="primary" @click="copyPublicKey">
                  <el-icon><DocumentCopy /></el-icon>
                  复制
                </el-button>
              </div>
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
        <el-button @click="handleTestConnection" :loading="isTestingConnection"
          >测试连接</el-button
        >
        <el-button
          type="primary"
          @click="handleSaveConfig"
          :loading="isSaving"
          :disabled="!connectionTested"
          >保存</el-button
        >
      </el-form-item>
    </el-form>
  </el-card>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from "vue";
import {
  ElMessage,
  ElMessageBox,
  type FormInstance,
  type FormRules,
} from "element-plus";
import { DocumentCopy, Refresh } from "@element-plus/icons-vue";
import {
  getGitConfigAPI,
  updateGitConfigAPI,
  generateSSHKeyAPI,
  testGitConnectionAPI,
} from "@/api/git";
import type { GitConfig } from "@/types/git";

const formRef = ref<FormInstance>();
const config = ref<GitConfig>({
  repoUrl: "",
  publicKey: "",
  branch: "main",
  path: "",
  authorName: "",
  authorEmail: "",
});

const isGeneratingKey = ref(false);
const isTestingConnection = ref(false);
const isSaving = ref(false);
const connectionTested = ref(false);

const displayPublicKey = computed(() => {
  if (!config.value.publicKey || config.value.publicKey.trim() === "") {
    return "(未生成密钥，请点击下方按钮生成)";
  }
  return config.value.publicKey;
});

const validateEmail = (_rule: unknown, value: string) => {
  const emailReg = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  if (!value) {
    return new Error("请输入作者邮箱");
  } else if (!emailReg.test(value)) {
    return new Error("请输入正确的邮箱格式");
  }
  return true;
};

const rules = ref<FormRules>({
  repoUrl: [{ required: true, message: "请输入仓库地址", trigger: "blur" }],
  authorName: [{ required: true, message: "请输入作者名称", trigger: "blur" }],
  authorEmail: [{ required: true, validator: validateEmail, trigger: "blur" }],
});

const resetConnectionStatus = () => {
  connectionTested.value = false;
};

const loadGitConfig = async () => {
  try {
    const res = await getGitConfigAPI();
    config.value = { ...res.config };

    if (!config.value.publicKey || config.value.publicKey.trim() === "") {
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
    const res = await generateSSHKeyAPI({
      authorName: config.value.authorName,
      authorEmail: config.value.authorEmail,
    });
    console.log("Generated public key:", {
      publicKeyLength: res?.publicKey?.length || 0,
    });
    if (res) {
      // 只更新公钥，私钥由后端保存到数据库
      config.value.publicKey = res.publicKey;
      resetConnectionStatus();
    }
  } catch {
    // 自动生成失败不用提示错误
  } finally {
    isGeneratingKey.value = false;
  }
};

const copyPublicKey = async () => {
  if (!config.value.publicKey || config.value.publicKey.trim() === "") {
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

const handleTestConnection = async () => {
  if (!config.value.repoUrl) {
    ElMessage.warning("请先填写仓库地址");
    return;
  }

  isTestingConnection.value = true;
  connectionTested.value = false;
  try {
    const res = await testGitConnectionAPI({
      repoUrl: config.value.repoUrl,
    });

    if (res.success) {
      ElMessage.success(res.message);
      connectionTested.value = true;
    } else {
      ElMessage.error(res.message);
      connectionTested.value = false;
    }
  } catch (error: unknown) {
    const err = error as { message?: string };
    ElMessage.error(err?.message || "测试连接失败");
    connectionTested.value = false;
  } finally {
    isTestingConnection.value = false;
  }
};

const handleSaveConfig = async () => {
  if (!formRef.value) return;
  if (!connectionTested.value) {
    ElMessage.warning("请先测试连接");
    return;
  }
  try {
    await formRef.value.validate();

    if (!config.value.publicKey || config.value.publicKey.trim() === "") {
      await autoGenerateSSHKey();
    }

    isSaving.value = true;
    try {
      await updateGitConfigAPI({
        repoUrl: config.value.repoUrl,
        branch: config.value.branch,
        path: config.value.path,
        authorName: config.value.authorName,
        authorEmail: config.value.authorEmail,
      });
      ElMessage.success("保存成功");
    } finally {
      isSaving.value = false;
    }
  } catch (error: unknown) {
    if (error !== false) {
      ElMessage.error("保存失败");
    }
  }
};

const handleGenerateSSHKey = async () => {
  try {
    await ElMessageBox.confirm(
      "重置SSH密钥会覆盖现有密钥，确定继续吗？\n\n重置后你需要将新的公钥重新添加到Git仓库中。",
      "提示",
      {
        confirmButtonText: "确定重置",
        cancelButtonText: "取消",
        type: "warning",
      },
    );
    isGeneratingKey.value = true;
    const res = await generateSSHKeyAPI({
      authorName: config.value.authorName,
      authorEmail: config.value.authorEmail,
    });
    if (res) {
      // 只更新公钥，私钥由后端保存到数据库
      config.value.publicKey = res.publicKey;
      resetConnectionStatus();
    }
    ElMessage.success("SSH密钥重置成功，请将新公钥添加到Git仓库");
  } catch (error: unknown) {
    if (error !== "cancel") {
      ElMessage.error("重置失败");
    }
  } finally {
    isGeneratingKey.value = false;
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
  font-family: "Courier New", Courier, monospace;
  font-size: 13px;
  line-height: 1.5;
  color: #303133;
}

.key-hint {
  margin-top: 10px;
}
</style>
