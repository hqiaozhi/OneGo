<template>
  <div
    class="index-container"
    :class="{ 'theme-dark': isDark, 'theme-light': !isDark }"
    :style="containerStyle"
  >
    <div class="main-wrapper">
      <!-- 顶部标题区 -->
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
          <!-- 搜索区域 -->
          <section class="search-section">
            <SearchBox 
              :bookmarks="bookmarks" 
              :isLightTheme="!isDark"
              @search="handleWebSearch" 
            />
          </section>
          
          <!-- 主内容区 -->
          <main class="main-content">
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
import { Setting, ArrowUp, ArrowDown } from "@element-plus/icons-vue";
import { getPublicBookmarksAPI, getBookmarksAPI } from "@/api/bookmark";
import { getCategoriesAPI } from "@/api/category";
import { useUserStore } from "@/stores/user";
import { useIndexSettingsStore } from "@/stores/indexSettings";
import SearchBox from "./pages/SearchBox.vue";
import CategoryMenu from "./pages/CategoryMenu.vue";
import ThemeToggle from "./pages/ThemeToggle.vue";
import BackgroundSettings from "./pages/BackgroundSettings.vue";
import BookmarkGrid from "./pages/BookmarkGrid.vue";
import type { Bookmark, Category } from "@/types";

defineOptions({
  name: "OneGoIndex",
});

const router = useRouter();
const userStore = useUserStore();
const indexSettings = useIndexSettingsStore();

const isLoggedIn = computed(() => !!userStore.token);
const isDark = computed(() => indexSettings.settings.theme === "dark");

const selectedCategoryId = ref<number | null>(null);
const bookmarks = ref<Bookmark[]>([]);
const categories = ref<Category[]>([]);
const loading = ref(false);
const showScrollButtons = ref(false);

// 计算样式
const containerStyle = computed(() => {
  const style: Record<string, string> = {};
  // 如果有自定义背景，就使用自定义背景
  if (indexSettings.settings.background) {
    style.background = indexSettings.settings.background;
  } else {
    // 没有自定义背景时，使用主题默认背景
    style.background = isDark.value ? "#151b20" : "#f5f1e8";
  }
  return style;
});

const filteredBookmarks = computed(() => {
  let result = bookmarks.value;
  
  // 按分类过滤
  if (selectedCategoryId.value !== null) {
    result = result.filter((b) => b.categoryId === selectedCategoryId.value);
  } else {
    // 选中“最近”时，按点击量倒序排序并只显示9个
    result = [...result].sort((a, b) => 
      b.visitCount - a.visitCount
    ).slice(0, 9);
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
    const res = await getCategoriesAPI();
    categories.value = res.list;
  } catch (error) {
    console.error("加载分类失败:", error);
  }
};

const handleCategorySelect = (categoryId: number | null) => {
  selectedCategoryId.value = categoryId;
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
  window.scrollTo({
    top: 0,
    behavior: "smooth"
  });
};

const scrollToBottom = () => {
  window.scrollTo({
    top: document.documentElement.scrollHeight,
    behavior: "smooth"
  });
};

const checkScroll = () => {
  // 使用 requestAnimationFrame 确保在DOM更新后检查
  requestAnimationFrame(() => {
    const documentHeight = document.documentElement.scrollHeight;
    const viewportHeight = window.innerHeight;
    // 检查是否有滚动条（文档高度大于视口高度）
    showScrollButtons.value = documentHeight > viewportHeight + 1;
  });
};

onMounted(() => {
  loadBookmarks();
  loadCategories();
  // 初始检查
  checkScroll();
  // 添加滚动和 resize 事件监听
  window.addEventListener("scroll", checkScroll);
  window.addEventListener("resize", checkScroll);
});

onUnmounted(() => {
  // 清理事件监听
  window.removeEventListener("scroll", checkScroll);
  window.removeEventListener("resize", checkScroll);
});
</script>

<style lang="scss" scoped>
.index-container {
  min-height: 100vh;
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
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 30px;
  flex-wrap: wrap;
  gap: 20px;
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
}

.sidebar-float {
  position: sticky;
  top: 120px;
  width: 200px;
  z-index: 100;
  transform: translateX(calc(-100% - 20px));
  margin-right: -200px;
}

.content-wrapper {
  width: 100%;
  max-width: 1000px;
}

.search-section {
  margin-bottom: 40px;
}

.main-content {
  display: flex;
  justify-content: center;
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
  transition: opacity 0.3s ease, transform 0.3s ease;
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


</style>
