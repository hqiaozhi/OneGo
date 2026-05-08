<!-- eslint-disable vue/multi-word-component-names -->
<template>
  <div class="totp-settings">
    <el-card class="totp-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <span>两步验证 (TOTP)</span>
        </div>
      </template>

      <div v-loading="loading" class="content">
        <el-alert
          :title="totpEnabled ? '两步验证已启用' : '两步验证未启用'"
          :type="totpEnabled ? 'success' : 'info'"
          :closable="false"
          show-icon
          class="status-alert"
        >
          <template #default>
            {{
              totpEnabled
                ? "您的账户已受两步验证保护，每次登录时需要输入验证码"
                : "启用两步验证可以提高账户安全性"
            }}
          </template>
        </el-alert>

        <div v-if="!totpEnabled && !showSetup" class="enable-section">
          <el-button type="primary" size="large" @click="handleStartSetup">
            启用两步验证
          </el-button>
        </div>

        <div v-if="showSetup" class="setup-section">
          <el-divider content-position="center">设置两步验证</el-divider>

          <div class="qrcode-section">
            <div class="qrcode-wrapper">
              <img
                v-if="qrCodeUrl"
                :src="qrCodeUrl"
                alt="TOTP QR Code"
                class="qrcode"
              />
              <div v-else class="qrcode-placeholder">加载中...</div>
            </div>
            <div class="secret-info">
              <p class="secret-label">手动输入密钥：</p>
              <el-input v-model="secret" readonly class="secret-input">
                <template #append>
                  <el-button @click="copySecret">
                    <el-icon><DocumentCopy /></el-icon>
                  </el-button>
                </template>
              </el-input>
            </div>
          </div>

          <el-divider content-position="center">验证绑定</el-divider>

          <el-form label-width="100px" class="verify-form">
            <el-form-item label="请输入验证码">
              <el-input
                v-model="verifyCode"
                placeholder="请输入6位验证码"
                maxlength="6"
                minlength="6"
                type="text"
                autocomplete="off"
                @input="handleCodeInput"
              />
            </el-form-item>
            <el-form-item>
              <el-button
                type="primary"
                :loading="verifying"
                :disabled="verifyCode.length !== 6"
                @click="handleVerifyAndEnable"
              >
                确认启用
              </el-button>
              <el-button @click="cancelSetup">取消</el-button>
            </el-form-item>
          </el-form>
        </div>

        <div v-if="totpEnabled" class="disable-section">
          <el-button type="danger" size="large" @click="handleStartDisable">
            禁用两步验证
          </el-button>
        </div>
      </div>
    </el-card>

    <el-dialog
      v-model="showDisableDialog"
      title="禁用两步验证"
      width="400px"
      :close-on-click-modal="false"
    >
      <el-form label-width="100px">
        <el-form-item label="验证码" required>
          <el-input
            v-model="disableCode"
            placeholder="请输入6位验证码"
            maxlength="6"
            minlength="6"
            type="text"
            autocomplete="off"
            @input="handleDisableCodeInput"
          />
        </el-form-item>
        <el-form-item label="密码" required>
          <el-input
            v-model="disablePassword"
            placeholder="请输入登录密码"
            type="password"
            show-password
            autocomplete="new-password"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showDisableDialog = false">取消</el-button>
        <el-button
          type="danger"
          :loading="disabling"
          :disabled="disableCode.length !== 6 || !disablePassword"
          @click="handleConfirmDisable"
        >
          确认禁用
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick } from "vue";
import { ElMessage } from "element-plus";
import { DocumentCopy } from "@element-plus/icons-vue";
import {
  getTotpStatusAPI,
  setupTotpAPI,
  enableTotpAPI,
  disableTotpAPI,
} from "@/api/totp";
import QRCode from "qrcode";

const loading = ref(false);
const totpEnabled = ref(false);
const showSetup = ref(false);
const qrCodeUrl = ref("");
const secret = ref("");
const verifyCode = ref("");
const verifying = ref(false);

const showDisableDialog = ref(false);
const disableCode = ref("");
const disablePassword = ref("");
const disabling = ref(false);

onMounted(async () => {
  await fetchStatus();
});

const fetchStatus = async () => {
  try {
    loading.value = true;
    const res = await getTotpStatusAPI();
    totpEnabled.value = res.enabled;
  } catch (error) {
    console.error("获取TOTP状态失败:", error);
  } finally {
    loading.value = false;
  }
};

const generateQRCode = async (otpUrl: string) => {
  try {
    const canvas = document.createElement("canvas");
    await QRCode.toCanvas(canvas, otpUrl, {
      width: 180,
      margin: 1,
      color: {
        dark: "#000000",
        light: "#ffffff",
      },
    });
    qrCodeUrl.value = canvas.toDataURL("image/png");
  } catch (error) {
    console.error("生成二维码失败:", error);
    ElMessage.error("生成二维码失败");
  }
};

const handleStartSetup = async () => {
  try {
    loading.value = true;
    const res = await setupTotpAPI();
    secret.value = res.totpSecret;
    showSetup.value = true;
    verifyCode.value = "";
    await nextTick();
    await generateQRCode(res.qrCodeURL);
  } catch (error) {
    console.error("获取TOTP配置失败:", error);
    ElMessage.error("获取TOTP配置失败");
  } finally {
    loading.value = false;
  }
};

const handleCodeInput = (value: string) => {
  const numericValue = value.replace(/\D/g, "").slice(0, 6);
  verifyCode.value = numericValue;
};

const validateCode = (code: string): boolean => {
  if (!/^\d{6}$/.test(code)) {
    ElMessage.warning("请输入6位数字验证码");
    return false;
  }
  return true;
};

const handleDisableCodeInput = (value: string) => {
  disableCode.value = value.replace(/\D/g, "").slice(0, 6);
};

const handleVerifyAndEnable = async () => {
  if (!validateCode(verifyCode.value)) {
    return;
  }

  try {
    verifying.value = true;
    const res = await enableTotpAPI({ code: verifyCode.value });
    if (res.enabled) {
      ElMessage.success("两步验证已启用");
      totpEnabled.value = true;
      showSetup.value = false;
      verifyCode.value = "";
      qrCodeUrl.value = "";
      secret.value = "";
    } else {
      ElMessage.error("启用失败");
    }
  } catch (error) {
    console.error("启用TOTP失败:", error);
  } finally {
    verifying.value = false;
  }
};

const cancelSetup = () => {
  showSetup.value = false;
  verifyCode.value = "";
  qrCodeUrl.value = "";
  secret.value = "";
};

const copySecret = async () => {
  try {
    await navigator.clipboard.writeText(secret.value);
    ElMessage.success("密钥已复制到剪贴板");
  } catch {
    ElMessage.error("复制失败");
  }
};

const handleStartDisable = () => {
  showDisableDialog.value = true;
  disableCode.value = "";
  disablePassword.value = "";
};

const handleConfirmDisable = async () => {
  if (!validateCode(disableCode.value)) {
    return;
  }
  if (!disablePassword.value) {
    ElMessage.warning("请输入登录密码");
    return;
  }

  try {
    disabling.value = true;
    const res = await disableTotpAPI({
      code: disableCode.value,
      password: disablePassword.value,
    });
    if (res.success) {
      ElMessage.success("两步验证已禁用");
      showDisableDialog.value = false;
      totpEnabled.value = false;
    } else {
      ElMessage.error(res.message || "禁用失败");
    }
  } catch (error) {
    console.error("禁用TOTP失败:", error);
  } finally {
    disabling.value = false;
  }
};
</script>

<style scoped lang="scss">
.totp-settings {
  padding: 20px;
  height: 100%;
  box-sizing: border-box;
  overflow-y: auto;
}

.totp-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-header span {
  font-weight: bold;
  font-size: 16px;
}

.content {
  min-height: 200px;
}

.status-alert {
  margin-bottom: 20px;
}

.enable-section,
.disable-section {
  display: flex;
  justify-content: center;
  margin-top: 30px;
}

.setup-section {
  margin-top: 20px;
}

.qrcode-section {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 20px;
  padding: 20px 0;
}

.qrcode-wrapper {
  background: #fff;
  padding: 10px;
}

.qrcode {
  width: 180px;
  height: 180px;
  border-radius: 20px;
}

.qrcode-placeholder {
  width: 180px;
  height: 180px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f5f7fa;
  color: #909399;
}

.secret-info {
  text-align: center;
}

.secret-label {
  margin-bottom: 8px;
  color: #606266;
  font-size: 14px;
}

.secret-input {
  width: 300px;
}

.verify-form {
  max-width: 400px;
  margin: 0 auto;
}

:deep(.el-divider__text) {
  background-color: transparent;
}
</style>
