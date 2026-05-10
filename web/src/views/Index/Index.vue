<template>
  <div
    class="index-container"
    :class="{ 'theme-dark': isDark, 'theme-light': !isDark }"
    :style="containerStyle"
  >
    <div class="main-wrapper">
      <!-- 顶部标题区 - 固定 -->
      <header class="header">
        <div class="header-left">
          <h1 class="title">OneGo</h1>
          <span class="subtitle">书签导航</span>
        </div>

        <div class="header-right">
          <div class="header-actions">
            <BackgroundSettings :isLightTheme="!isDark" />
            <ThemeToggle :isLightTheme="!isDark" />
            <el-button circle @click="goToAdmin" class="admin-btn">
              <el-icon><Setting /></el-icon>
            </el-button>
          </div>
        </div>
      </header>

      <div class="content-layout">
        <!-- 固定悬浮的分类菜单 -->
        <aside class="sidebar-float">
          <CategoryMenu
            :categories="categories"
            :bookmarks="bookmarks"
            :selectedCategoryId="selectedCategoryId"
            :isLightTheme="!isDark"
            @select="handleCategorySelect"
          />
        </aside>

        <div class="content-wrapper">
          <!-- 每日一句区域 -->
          <section class="daily-quote-section">
            <div
              class="daily-quote-container"
              :class="{ 'theme-light': !isDark }"
            >
              <div v-if="loadingQuote" class="quote-loading">
                <el-icon class="is-loading" :size="20"><Loading /></el-icon>
              </div>
              <div v-else-if="dailyQuote" class="quote-content">
                <div class="quote-text">{{ dailyQuote.quote }}</div>
                <div v-if="dailyQuote.author" class="quote-author">
                  —— {{ dailyQuote.author }}
                </div>
              </div>
            </div>
          </section>

          <!-- 搜索区域 - 固定 -->
          <section class="search-section">
            <SearchBox
              :bookmarks="bookmarks"
              :isLightTheme="!isDark"
              @search="handleWebSearch"
            />
          </section>

          <!-- 主内容区 - 可滑动 -->
          <main class="main-content" ref="mainContentRef">
            <!-- 书签网格 -->
            <section class="content-area">
              <BookmarkGrid
                :bookmarks="filteredBookmarks"
                :loading="loading"
                :isLightTheme="!isDark"
              />
            </section>
          </main>
        </div>
      </div>
    </div>

    <!-- 滚动按钮 -->
    <Transition name="fade-up">
      <div class="scroll-buttons" v-show="showScrollButtons">
        <div class="scroll-btn" @click="scrollToTop">
          <el-icon><ArrowUp /></el-icon>
        </div>
        <div class="scroll-btn" @click="scrollToBottom">
          <el-icon><ArrowDown /></el-icon>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from "vue";
import { useRouter } from "vue-router";
import { ElMessage } from "element-plus";
import { Setting, ArrowUp, ArrowDown, Loading } from "@element-plus/icons-vue";
import { getPublicBookmarksAPI, getBookmarksAPI } from "@/api/bookmark";
import { getCategoriesAPI } from "@/api/category";
import { getDailyQuoteAPI } from "@/api/daily";
import { useUserStore } from "@/stores/user";
import { useIndexSettingsStore } from "@/stores/indexSettings";
import SearchBox from "./pages/SearchBox.vue";
import CategoryMenu from "./pages/CategoryMenu.vue";
import ThemeToggle from "./pages/ThemeToggle.vue";
import BackgroundSettings from "./pages/BackgroundSettings.vue";
import BookmarkGrid from "./pages/BookmarkGrid.vue";
import type { Bookmark, Category } from "@/types";
import type { DailyQuote } from "@/api/daily";

defineOptions({
  name: "OneGoIndex",
});

const router = useRouter();
const userStore = useUserStore();
const indexSettings = useIndexSettingsStore();

const mainContentRef = ref<HTMLElement | null>(null);

const isLoggedIn = computed(() => !!userStore.token);
const isDark = computed(() => indexSettings.settings.theme === "dark");

// 从 localStorage 读取上次选中的分类
const STORAGE_KEY = "onego_selected_category";
const getSavedCategoryId = (): number | null => {
  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved === null) return null;
    const id = parseInt(saved, 10);
    return isNaN(id) ? null : id;
  } catch {
    return null;
  }
};

const selectedCategoryId = ref<number | null>(getSavedCategoryId());
const bookmarks = ref<Bookmark[]>([]);
const categories = ref<Category[]>([]);
const loading = ref(false);
const showScrollButtons = ref(false);
const dailyQuote = ref<DailyQuote | null>(null);
const loadingQuote = ref(false);

// 计算样式
const containerStyle = computed(() => {
  const style: Record<string, string> = {};
  // 如果有自定义背景，就使用自定义背景
  if (indexSettings.settings.background) {
    const bg = indexSettings.settings.background;
    // 检查是否是图片 URL 或 DataURL
    if (bg.startsWith("data:image") || bg.startsWith("http")) {
      style.backgroundImage = `url(${bg})`;
      style.backgroundSize = "cover";
      style.backgroundPosition = "center";
      style.backgroundAttachment = "fixed";
    } else {
      // 是渐变或颜色
      style.background = bg;
    }
  } else {
    // 没有自定义背景时，使用主题默认背景
    style.background = isDark.value ? "#151b20" : "#f5f1e8";
  }
  console.log("[Index] 容器样式:", style);
  return style;
});

const filteredBookmarks = computed(() => {
  let result = bookmarks.value;

  // 按分类过滤
  if (selectedCategoryId.value !== null) {
    result = result.filter((b) => b.categoryId === selectedCategoryId.value);
  } else {
    // 选中"最近"时，按点击量倒序排序显示12条
    result = [...result]
      .sort((a, b) => b.visitCount - a.visitCount)
      .slice(0, 12);
  }

  return result;
});

const loadBookmarks = async () => {
  loading.value = true;
  try {
    let res;
    if (isLoggedIn.value) {
      res = await getBookmarksAPI({ pageSize: 10000 });
    } else {
      res = await getPublicBookmarksAPI({ pageSize: 10000 });
    }
    bookmarks.value = res.list;
    // 加载完成后重新检查
    setTimeout(checkScroll, 100);
  } catch {
    ElMessage.error("加载书签失败");
  } finally {
    loading.value = false;
  }
};

const loadCategories = async () => {
  try {
    const res = await getCategoriesAPI({ pageSize: 10000 });
    categories.value = res.list;
    // 验证一下保存的分类是否还存在
    if (selectedCategoryId.value !== null) {
      const categoryExists = categories.value.some(
        (c) => c.id === selectedCategoryId.value,
      );
      if (!categoryExists) {
        selectedCategoryId.value = null;
        localStorage.removeItem(STORAGE_KEY);
      }
    }
  } catch (error) {
    console.error("加载分类失败:", error);
  }
};

const loadDailyQuote = async () => {
  loadingQuote.value = true;
  try {
    const res = await getDailyQuoteAPI();
    dailyQuote.value = res;
  } catch (error) {
    console.error("加载每日一句失败:", error);
  } finally {
    loadingQuote.value = false;
  }
};

const handleCategorySelect = (categoryId: number | null) => {
  selectedCategoryId.value = categoryId;
  // 保存到 localStorage
  try {
    if (categoryId === null) {
      localStorage.removeItem(STORAGE_KEY);
    } else {
      localStorage.setItem(STORAGE_KEY, categoryId.toString());
    }
  } catch {
    // 忽略存储错误
  }
  // 分类切换后检查滚动条
  setTimeout(checkScroll, 100);
};

const handleWebSearch = (_query: string) => {
  // 网页搜索事件，暂不影响书签搜索
};

const goToAdmin = () => {
  router.push("/admin");
};

const scrollToTop = () => {
  if (mainContentRef.value) {
    mainContentRef.value.scrollTo({
      top: 0,
      behavior: "smooth",
    });
  }
};

const scrollToBottom = () => {
  if (mainContentRef.value) {
    mainContentRef.value.scrollTo({
      top: mainContentRef.value.scrollHeight,
      behavior: "smooth",
    });
  }
};

const checkScroll = () => {
  // 使用 requestAnimationFrame 确保在DOM更新后检查
  requestAnimationFrame(() => {
    if (mainContentRef.value) {
      const scrollHeight = mainContentRef.value.scrollHeight;
      const clientHeight = mainContentRef.value.clientHeight;
      // 检查是否有滚动条（内容高度大于可视高度）
      showScrollButtons.value = scrollHeight > clientHeight + 1;
    }
  });
};

onMounted(() => {
  loadBookmarks();
  loadCategories();
  loadDailyQuote();
  // 初始检查
  setTimeout(checkScroll, 100);
});

onUnmounted(() => {
  // 清理
});
</script>

<style lang="scss" scoped>
.index-container {
  height: 100vh;
  overflow: hidden;
  padding: 20px;
  background-size: cover;
  background-position: center;
  background-attachment: fixed;
}

.theme-dark {
  // 暗色主题
  color-scheme: dark;
}

.theme-light {
  // 亮色主题
  color-scheme: light;

  .header-left {
    .title {
      color: #303133;
      text-shadow: 0 2px 10px rgba(255, 255, 255, 0.8);
    }
    .subtitle {
      color: rgba(0, 0, 0, 0.6);
    }
  }

  .admin-btn {
    background: rgba(0, 0, 0, 0.08);
    color: #606266;
    border: 1px solid rgba(0, 0, 0, 0.1);

    &:hover {
      background: rgba(0, 0, 0, 0.12);
      color: #303133;
    }
  }

  .scroll-btn {
    background: rgba(0, 0, 0, 0.08);
    border: 1px solid rgba(0, 0, 0, 0.1);
    color: #606266;

    &:hover {
      background: rgba(0, 0, 0, 0.12);
      color: #303133;
    }
  }
}

.main-wrapper {
  max-width: 1400px;
  margin: 0 auto;
  height: 100%;
  display: flex;
  flex-direction: column;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 20px;
  flex-shrink: 0;
}

.header-left {
  display: flex;
  align-items: baseline;
  gap: 15px;
}

.title {
  margin: 0;
  font-size: 36px;
  font-weight: 700;
  color: white;
  text-shadow: 0 2px 10px rgba(0, 0, 0, 0.3);
}

.subtitle {
  color: rgba(255, 255, 255, 0.6);
  font-size: 14px;
}

.header-right {
  display: flex;
  gap: 15px;
  align-items: center;
  flex-wrap: wrap;
}

.header-actions {
  display: flex;
  gap: 10px;
  align-items: center;
}

.admin-btn {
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

.content-layout {
  display: flex;
  justify-content: center;
  align-items: flex-start;
  flex: 1;
  overflow: hidden;
  min-height: 0;
  padding-top: 50px;
}

.sidebar-float {
  position: sticky;
  margin-top: 120px;
  width: 180px;
  z-index: 100;
  transform: translateX(calc(-100% - 20px));
  margin-right: -180px;
}

.content-wrapper {
  width: 100%;
  max-width: 1000px;
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
}

.daily-quote-section {
  flex-shrink: 0;
}

.daily-quote-container {
  max-width: 800px;
  margin: 0 auto;
  padding: 16px 24px;
  text-align: center;
}

.quote-loading {
  display: flex;
  justify-content: center;
  align-items: center;
  color: rgba(255, 255, 255, 0.4);
}

.daily-quote-container.theme-light .quote-loading {
  color: #c0c4cc;
}

.quote-content {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.quote-text {
  font-size: 14px;
  font-weight: 400;
  color: rgba(255, 255, 255, 0.7);
  line-height: 1.5;
}

.daily-quote-container.theme-light .quote-text {
  color: #606266;
}

.quote-author {
  font-size: 12px;
  color: rgba(255, 255, 255, 0.5);
  font-style: italic;
}

.daily-quote-container.theme-light .quote-author {
  color: #909399;
}

.search-section {
  flex-shrink: 0;
  padding-bottom: 20px;
}

.main-content {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
  min-height: 0;
  padding-bottom: 20px;

  &::-webkit-scrollbar {
    width: 8px;
  }

  &::-webkit-scrollbar-track {
    background: transparent;
  }

  &::-webkit-scrollbar-thumb {
    background: transparent;
    border-radius: 4px;
  }

  &:hover::-webkit-scrollbar-thumb {
    background: rgba(255, 255, 255, 0.2);
  }

  &:hover::-webkit-scrollbar-track {
    background: rgba(255, 255, 255, 0.05);
  }
}

.content-area {
  width: 100%;
}

.scroll-buttons {
  position: fixed;
  right: 20px;
  bottom: 20px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  z-index: 1000;
}

.fade-up-enter-active,
.fade-up-leave-active {
  transition:
    opacity 0.3s ease,
    transform 0.3s ease;
}

.fade-up-enter-from,
.fade-up-leave-to {
  opacity: 0;
  transform: translateY(20px);
}

.scroll-btn {
  background: rgba(255, 255, 255, 0.15);
  border: 1px solid rgba(255, 255, 255, 0.2);
  color: white;
  width: 40px;
  height: 40px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background 0.2s;

  &:hover {
    background: rgba(255, 255, 255, 0.25);
  }

  .el-icon {
    font-size: 20px;
    display: flex;
    align-items: center;
    justify-content: center;
  }
}

// 亮色主题的滚动条样式
.theme-light {
  .main-content {
    &::-webkit-scrollbar-thumb {
      background: transparent;
    }

    &:hover::-webkit-scrollbar-thumb {
      background: rgba(0, 0, 0, 0.15);
    }

    &:hover::-webkit-scrollbar-track {
      background: rgba(0, 0, 0, 0.05);
    }
  }
}
</style>
