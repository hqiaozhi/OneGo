<template>
  <div class="background-settings-wrapper" :class="{ 'theme-light': isLightTheme }">
    <el-popover
      placement="bottom"
      :width="300"
      trigger="click"
      v-model:visible="showPopover"
    >
      <div class="background-settings">
        <div class="settings-section">
          <h4 class="section-title">预设背景</h4>
          <div class="preset-backgrounds">
            <div
              v-for="bg in presetBackgrounds"
              :key="bg.id"
              class="preset-item"
              :class="{ active: currentBackground === bg.url }"
              :style="{ background: bg.url }"
              @click="selectBackground(bg.url, bg.theme, bg.color)"
            />
          </div>
        </div>
        
        <div class="settings-section">
          <h4 class="section-title">自定义图片</h4>
          <div class="custom-upload">
            <el-upload
              class="avatar-uploader"
              :show-file-list="false"
              :on-success="handleUploadSuccess"
              :before-upload="beforeUpload"
              accept="image/*"
              action="#"
            >
              <div class="upload-placeholder">
                <el-icon class="upload-icon"><Plus /></el-icon>
                <span class="upload-text">上传背景</span>
              </div>
            </el-upload>
          </div>
        </div>
        
        <div class="settings-section">
          <h4 class="section-title">背景色</h4>
          <div class="color-picker">
            <el-color-picker v-model="backgroundColor" @change="handleColorChange" />
          </div>
        </div>
        
        <div class="settings-section">
          <el-button size="small" @click="resetBackground" style="width: 100%">
            重置默认
          </el-button>
        </div>
      </div>
      
      <template #reference>
        <el-button circle class="bg-settings-btn">
          <el-icon><Picture /></el-icon>
        </el-button>
      </template>
    </el-popover>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from "vue";
import { Plus, Picture } from "@element-plus/icons-vue";
import { ElMessage } from "element-plus";
import { useIndexSettingsStore } from "@/stores/indexSettings";

const props = defineProps<{
  isLightTheme?: boolean;
}>();

// 使用props来避免未使用变量警告
void props;

const indexSettings = useIndexSettingsStore();
const showPopover = ref(false);

const presetBackgrounds = [
  {
    id: 1,
    name: "渐变蓝",
    url: "linear-gradient(135deg, #667eea 0%, #764ba2 100%)",
    color: "#667eea",
    theme: "dark" as const,
  },
  {
    id: 2,
    name: "日落橙",
    url: "linear-gradient(135deg, #f093fb 0%, #f5576c 100%)",
    color: "#f5576c",
    theme: "dark" as const,
  },
  {
    id: 3,
    name: "清新绿",
    url: "linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)",
    color: "#4facfe",
    theme: "dark" as const,
  },
  {
    id: 4,
    name: "深邃紫",
    url: "linear-gradient(135deg, #30cfd0 0%, #330867 100%)",
    color: "#330867",
    theme: "dark" as const,
  },
  {
    id: 5,
    name: "浅蓝",
    url: "linear-gradient(135deg, #a8edea 0%, #fed6e3 100%)",
    color: "#a8edea",
    theme: "light" as const,
  },
  {
    id: 6,
    name: "浅粉",
    url: "linear-gradient(135deg, #ffecd2 0%, #fcb69f 100%)",
    color: "#ffecd2",
    theme: "light" as const,
  },
  {
    id: 7,
    name: "薄荷绿",
    url: "linear-gradient(135deg, #d4fc79 0%, #96e6a1 100%)",
    color: "#d4fc79",
    theme: "light" as const,
  },
  {
    id: 8,
    name: "浅紫",
    url: "linear-gradient(135deg, #e0c3fc 0%, #8ec5fc 100%)",
    color: "#e0c3fc",
    theme: "light" as const,
  },
];

const currentBackground = computed(() => indexSettings.background);
const backgroundColor = ref("#151b20");

// 监听背景变化，同步更新颜色选择器
watch(currentBackground, (bg) => {
  if (bg) {
    // 查找对应的预设背景
    const preset = presetBackgrounds.find(p => p.url === bg);
    if (preset) {
      backgroundColor.value = preset.color;
    } else if (bg.startsWith("#")) {
      backgroundColor.value = bg;
    }
  }
}, { immediate: true });

const selectBackground = (url: string, theme: "light" | "dark", color: string) => {
  backgroundColor.value = color;
  indexSettings.setBackgroundWithTheme(url, theme);
  showPopover.value = false;
};

const handleColorChange = (color: string | null) => {
  if (color) {
    const theme = isDarkColor(color) ? "dark" : "light";
    indexSettings.setBackgroundWithTheme(color, theme);
  }
};

const handleUploadSuccess = (_response: unknown) => {
  // 在实际应用中，这里应该处理上传到服务器后返回的图片URL
  ElMessage.success("背景上传成功");
};

const beforeUpload = (file: File) => {
  const isImage = file.type.startsWith("image/");
  const isLt5M = file.size / 1024 / 1024 < 5;
  
  if (!isImage) {
    ElMessage.error("只能上传图片文件!");
    return false;
  }
  if (!isLt5M) {
    ElMessage.error("图片大小不能超过 5MB!");
    return false;
  }
  
  // 将文件转换为DataURL
  const reader = new FileReader();
  reader.onload = (e) => {
    const dataUrl = e.target?.result as string;
    // 尝试压缩图片，减小大小
    compressImage(dataUrl).then((compressedDataUrl) => {
      // 设置背景，同时根据图片设置主题（默认深色）
      indexSettings.setBackgroundWithTheme(compressedDataUrl, "dark");
      ElMessage.success("背景上传成功");
      showPopover.value = false;
    }).catch(() => {
      // 压缩失败，直接使用原图
      indexSettings.setBackgroundWithTheme(dataUrl, "dark");
      ElMessage.success("背景上传成功");
      showPopover.value = false;
    });
  };
  reader.onerror = () => {
    ElMessage.error("文件读取失败，请重试");
  };
  reader.readAsDataURL(file);
  
  return false; // 阻止自动上传
};

// 图片压缩函数
const compressImage = (dataUrl: string, maxWidth = 1920, maxHeight = 1080): Promise<string> => {
  return new Promise((resolve, reject) => {
    const img = new Image();
    img.onload = () => {
      let width = img.width;
      let height = img.height;
      
      // 计算缩放比例
      if (width > maxWidth) {
        height = Math.round((height * maxWidth) / width);
        width = maxWidth;
      }
      if (height > maxHeight) {
        width = Math.round((width * maxHeight) / height);
        height = maxHeight;
      }
      
      // 使用canvas压缩
      const canvas = document.createElement("canvas");
      canvas.width = width;
      canvas.height = height;
      const ctx = canvas.getContext("2d");
      if (!ctx) {
        reject(new Error("Canvas context not available"));
        return;
      }
      ctx.drawImage(img, 0, 0, width, height);
      
      // 转换为jpeg，质量0.8
      resolve(canvas.toDataURL("image/jpeg", 0.8));
    };
    img.onerror = reject;
    img.src = dataUrl;
  });
};

// 判断颜色是深色还是浅色
function isDarkColor(color: string): boolean {
  // 简单的判断逻辑：如果是 hex 颜色，判断 RGB 平均值
  if (color.startsWith("#")) {
    let hex = color;
    // 处理 3位 hex 转 6位
    if (hex.length === 4) {
      hex = "#" + hex[1] + hex[1] + hex[2] + hex[2] + hex[3] + hex[3];
    }
    const r = parseInt(hex.slice(1, 3), 16);
    const g = parseInt(hex.slice(3, 5), 16);
    const b = parseInt(hex.slice(5, 7), 16);
    const brightness = (r * 299 + g * 587 + b * 114) / 1000;
    return brightness < 128; // 使用标准的 128 阈值
  }
  // 渐变等复杂颜色，默认返回 true（暗色）
  return true;
};

const resetBackground = () => {
  indexSettings.resetBackground();
  showPopover.value = false;
};
</script>

<style lang="scss" scoped>
.background-settings {
  padding: 16px;
}

.settings-section {
  margin-bottom: 20px;
  
  &:last-child {
    margin-bottom: 0;
  }
}

.section-title {
  margin: 0 0 12px 0;
  font-size: 14px;
  font-weight: 600;
  color: #303133;
}

.preset-backgrounds {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 8px;
}

.preset-item {
  width: 100%;
  aspect-ratio: 1;
  border-radius: 8px;
  cursor: pointer;
  background-size: cover;
  background-position: center;
  border: 2px solid transparent;
  
  &.active {
    border-color: #409eff;
    box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.3);
  }
}

.custom-upload {
  .avatar-uploader {
    width: 100%;
  }
  
  .upload-placeholder {
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      gap: 8px;
      padding: 20px;
      border: 2px dashed #dcdfe6;
      border-radius: 8px;
      cursor: pointer;
    
    &:hover {
      border-color: #409eff;
    }
    
    .upload-icon {
      font-size: 24px;
      color: #909399;
    }
    
    .upload-text {
      font-size: 14px;
      color: #909399;
    }
  }
}

.color-picker {
  display: flex;
  justify-content: flex-start;
}

.bg-settings-btn {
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
.background-settings-wrapper.theme-light {
  .bg-settings-btn {
    background: rgba(0, 0, 0, 0.08);
    color: #606266;
    
    &:hover {
      background: rgba(0, 0, 0, 0.12);
      color: #303133;
    }
  }
}
</style>
