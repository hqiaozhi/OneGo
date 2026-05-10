import { defineStore } from "pinia";
import { ref, computed } from "vue";

const STORAGE_KEY = "onego_index_settings";

interface IndexSettings {
  theme: "light" | "dark";
  background: string;
  customImage: string; // 专门保存自定义图片
  backgroundOpacity: number;
  showSearchBox: boolean;
  showCategoryMenu: boolean;
}

const DEFAULT_SETTINGS: IndexSettings = {
  theme: "dark",
  background: "", // 空表示使用主题默认背景
  customImage: "", // 保存上传的自定义图片
  backgroundOpacity: 1,
  showSearchBox: true,
  showCategoryMenu: true,
};

export const useIndexSettingsStore = defineStore("indexSettings", () => {
  const settings = ref<IndexSettings>(loadSettings());

  function loadSettings(): IndexSettings {
    try {
      const stored = localStorage.getItem(STORAGE_KEY);
      if (stored) {
        return { ...DEFAULT_SETTINGS, ...JSON.parse(stored) };
      }
    } catch (e) {
      console.error("Failed to load index settings:", e);
    }
    return DEFAULT_SETTINGS;
  }

  function saveSettings() {
    try {
      const dataToSave = JSON.stringify(settings.value);
      const dataSize = new Blob([dataToSave]).size;
      console.log(
        `[indexSettings] 保存设置，数据大小: ${(dataSize / 1024).toFixed(2)}KB`,
      );

      localStorage.setItem(STORAGE_KEY, dataToSave);
      console.log("[indexSettings] 设置保存成功");
    } catch (e) {
      console.error("[indexSettings] 保存失败:", e);

      // 检查是否是配额问题
      if (
        e instanceof DOMException &&
        (e.name === "QuotaExceededError" || e.code === 22)
      ) {
        console.error(
          "[indexSettings] localStorage 配额不足，尝试清理历史数据或使用默认设置",
        );
      }
    }
  }

  function setTheme(theme: "light" | "dark") {
    settings.value.theme = theme;
    settings.value.background = ""; // 切换主题时，恢复使用主题默认背景
    applyTheme(theme);
    saveSettings();
  }

  function setBackground(background: string) {
    // 如果是图片，也保存到 customImage
    if (
      background &&
      (background.startsWith("data:image") || background.startsWith("http"))
    ) {
      settings.value.customImage = background;
    }
    settings.value.background = background;
    saveSettings();
  }

  function setBackgroundWithTheme(background: string, theme: "light" | "dark") {
    // 如果是图片，也保存到 customImage
    if (
      background &&
      (background.startsWith("data:image") || background.startsWith("http"))
    ) {
      settings.value.customImage = background;
    }
    settings.value.theme = theme;
    settings.value.background = background;
    applyTheme(theme);
    saveSettings();
  }

  // 使用自定义图片作为背景
  function useCustomImage() {
    if (settings.value.customImage) {
      settings.value.background = settings.value.customImage;
      saveSettings();
    }
  }

  // 清除自定义图片
  function clearCustomImage() {
    settings.value.customImage = "";
    // 如果当前正在使用自定义图片，也清除背景
    if (
      settings.value.background &&
      (settings.value.background.startsWith("data:image") ||
        settings.value.background.startsWith("http"))
    ) {
      settings.value.background = "";
    }
    saveSettings();
  }

  function setBackgroundOpacity(opacity: number) {
    settings.value.backgroundOpacity = opacity;
    saveSettings();
  }

  function resetBackground() {
    settings.value.background = ""; // 重置为空，使用主题默认背景
    settings.value.backgroundOpacity = DEFAULT_SETTINGS.backgroundOpacity;
    saveSettings();
  }

  function resetSettings() {
    settings.value = { ...DEFAULT_SETTINGS };
    applyTheme(settings.value.theme);
    saveSettings();
  }

  function applyTheme(theme: "light" | "dark") {
    const html = document.documentElement;
    if (theme === "dark") {
      html.classList.add("dark");
      html.classList.remove("light");
    } else {
      html.classList.add("light");
      html.classList.remove("dark");
    }
  }

  // 初始化时应用主题
  applyTheme(settings.value.theme);

  return {
    settings,
    theme: computed(() => settings.value.theme),
    background: computed(() => settings.value.background),
    customImage: computed(() => settings.value.customImage),
    backgroundOpacity: computed(() => settings.value.backgroundOpacity),
    setTheme,
    setBackground,
    setBackgroundWithTheme,
    useCustomImage,
    clearCustomImage,
    setBackgroundOpacity,
    resetBackground,
    resetSettings,
  };
});
