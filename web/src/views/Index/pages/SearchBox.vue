<template>
  <div class="search-box-container" :class="{ 'theme-light': isLightTheme }">
    <div class="search-box-wrapper">
      <!-- 搜索引擎选择器（圆圈按钮） -->
      <el-popover
        placement="bottom"
        :width="200"
        trigger="click"
        v-model:visible="showEngineSelector"
      >
        <div class="engine-list">
          <div
            v-for="engine in engines"
            :key="engine.id"
            class="engine-item"
            :class="{ active: selectedEngine === engine.id }"
            @click="selectEngine(engine.id)"
          >
            <img :src="engine.icon" :alt="engine.name" class="engine-icon" />
            <span class="engine-name">{{ engine.name }}</span>
          </div>
        </div>
        <template #reference>
          <div class="engine-button" @click.stop>
            <img
              :src="currentEngine.icon"
              :alt="currentEngine.name"
              class="current-engine-icon"
            />
          </div>
        </template>
      </el-popover>

      <!-- 搜索输入框 -->
      <el-input
        v-model="searchQuery"
        :placeholder="`搜索书签或在${selectedEngineName}中搜索`"
        size="large"
        @keyup.enter="handleSearch"
        @input="handleInput"
        @focus="showSuggestions = true"
        class="search-input"
      >
        <template #suffix>
          <!-- 清除按钮 -->
          <el-icon
            class="clear-icon"
            @click.stop="clearSearch"
            v-if="searchQuery"
          >
            <Close />
          </el-icon>
          <!-- 搜索按钮 -->
          <el-icon
            class="search-icon"
            @click.stop="handleSearch"
            :style="{ marginLeft: searchQuery ? '8px' : '0' }"
          >
            <Search />
          </el-icon>
        </template>
      </el-input>
    </div>

    <!-- 书签建议下拉框 -->
    <div
      v-if="showSuggestions && filteredBookmarks.length > 0"
      class="suggestions-dropdown"
    >
      <div class="suggestions-header">
        <el-icon><Star /></el-icon>
        <span>匹配的书签 ({{ filteredBookmarks.length }})</span>
      </div>
      <div class="suggestions-list">
        <div
          v-for="bookmark in filteredBookmarks"
          :key="bookmark.id"
          class="suggestion-item"
          @click="visitBookmark(bookmark)"
        >
          <div class="suggestion-icon">
            <img
              v-if="bookmark.icon"
              :src="bookmark.icon"
              :alt="bookmark.name"
              class="bookmark-icon"
              @error="handleIconError"
            />
            <div v-else class="bookmark-icon-placeholder">
              <el-icon><Link /></el-icon>
            </div>
          </div>
          <div class="suggestion-content">
            <div class="suggestion-name">{{ bookmark.name }}</div>
            <div v-if="bookmark.description" class="suggestion-desc">
              {{ bookmark.description }}
            </div>
            <div v-if="bookmark.tags" class="suggestion-tags">
              <el-tag
                v-for="(tag, idx) in bookmark.tags
                  .split(',')
                  .filter((t) => t.trim())"
                :key="idx"
                size="small"
                type="info"
              >
                {{ tag }}
              </el-tag>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from "vue";
import { Search, Close, Star, Link } from "@element-plus/icons-vue";
import { visitBookmarkAPI } from "@/api/bookmark";
import type { Bookmark } from "@/types";

const emit = defineEmits(["search"]);

interface SearchEngine {
  id: string;
  name: string;
  url: string;
  icon: string;
}

const props = defineProps<{
  bookmarks: Bookmark[];
  isLightTheme?: boolean;
}>();

const engines: SearchEngine[] = [
  {
    id: "baidu",
    name: "百度",
    url: "https://www.baidu.com/s?wd=",
    icon: "https://www.baidu.com/favicon.ico",
  },
  {
    id: "bing",
    name: "Bing",
    url: "https://www.bing.com/search?q=",
    icon: "https://www.bing.com/favicon.ico",
  },
  {
    id: "sogou",
    name: "搜狗",
    url: "https://www.sogou.com/web?query=",
    icon: "https://www.sogou.com/favicon.ico",
  },
  {
    id: "360",
    name: "360搜索",
    url: "https://www.so.com/s?q=",
    icon: "https://www.so.com/favicon.ico",
  },
  {
    id: "weibo",
    name: "微博搜索",
    url: "https://s.weibo.com/weibo?q=",
    icon: "https://weibo.com/favicon.ico",
  },
  {
    id: "toutiao",
    name: "头条搜索",
    url: "https://so.toutiao.com/search?dvpf=pc&source=input&keyword=",
    icon: "https://www.toutiao.com/favicon.ico",
  },
  {
    id: "zhihu",
    name: "知乎",
    url: "https://www.zhihu.com/search?q=",
    icon: "https://static.zhihu.com/heifetz/favicon.ico",
  },
];

const selectedEngine = ref("baidu");
const searchQuery = ref("");
const showSuggestions = ref(false);
const showEngineSelector = ref(false);

const currentEngine = computed(() => {
  // 使用类型断言告诉TypeScript这不会是undefined
  const found = engines.find((e) => e.id === selectedEngine.value);
  return (found as SearchEngine) ?? engines[1];
});

const selectedEngineName = computed(() => {
  return currentEngine.value.name;
});

const filteredBookmarks = computed(() => {
  if (!searchQuery.value.trim()) return [];

  const keyword = searchQuery.value.toLowerCase();
  return props.bookmarks
    .filter((b) => {
      const nameMatch = b.name.toLowerCase().includes(keyword);
      const urlMatch = b.url.toLowerCase().includes(keyword);
      const descMatch = b.description
        ? b.description.toLowerCase().includes(keyword)
        : false;
      const tagsMatch = b.tags ? b.tags.toLowerCase().includes(keyword) : false;
      return nameMatch || urlMatch || descMatch || tagsMatch;
    })
    .slice(0, 5); // 最多显示5个建议
});

const selectEngine = (engineId: string) => {
  selectedEngine.value = engineId;
  showEngineSelector.value = false;
};

const handleInput = () => {
  // 输入时自动显示书签建议
  showSuggestions.value = true;
};

const handleSearch = () => {
  if (!searchQuery.value.trim()) return;

  // 关闭建议框
  showSuggestions.value = false;

  const engine = currentEngine.value;
  window.open(
    `${engine.url}${encodeURIComponent(searchQuery.value)}`,
    "_blank",
  );
  emit("search", searchQuery.value);
};

const clearSearch = () => {
  searchQuery.value = "";
  showSuggestions.value = false;
};

const visitBookmark = (bookmark: Bookmark) => {
  window.open(bookmark.url, "_blank");
  showSuggestions.value = false;
  visitBookmarkAPI(bookmark.id).catch(() => {});
};

const handleIconError = (e: Event) => {
  const img = e.target as HTMLImageElement;
  img.style.display = "none";
};

// 点击外部关闭建议框
const handleClickOutside = (event: MouseEvent) => {
  const target = event.target as HTMLElement;
  if (!target.closest(".search-box-container")) {
    showSuggestions.value = false;
  }
};

import { onMounted, onUnmounted } from "vue";
onMounted(() => {
  document.addEventListener("click", handleClickOutside);
});
onUnmounted(() => {
  document.removeEventListener("click", handleClickOutside);
});
</script>

<style lang="scss" scoped>
.search-box-container {
  width: 100%;
  max-width: 800px;
  margin: 0 auto;
  position: relative;
}

.search-box-wrapper {
  display: flex;
  gap: 10px;
  background: rgba(255, 255, 255, 0.95);
  border-radius: 50px;
  padding: 8px 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
}

.engine-button {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: rgba(64, 158, 255, 0.1);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  flex-shrink: 0;

  &:hover {
    background: rgba(64, 158, 255, 0.2);
    transform: scale(1.05);
  }
}

.current-engine-icon {
  width: 24px;
  height: 24px;
  border-radius: 4px;
}

.engine-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.engine-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  border-radius: 8px;
  cursor: pointer;

  &:hover {
    background: rgba(64, 158, 255, 0.1);
  }

  &.active {
    background: rgba(64, 158, 255, 0.2);
  }
}

.engine-icon {
  width: 24px;
  height: 24px;
  border-radius: 4px;
}

.engine-name {
  font-size: 14px;
  color: #303133;
  font-weight: 500;
}

.search-input {
  flex: 1;

  :deep(.el-input__wrapper) {
    background: transparent;
    border: none;
    box-shadow: none;
    padding: 4px 12px;
  }

  .search-icon {
    font-size: 20px;
    color: #909399;
    cursor: pointer;

    &:hover {
      color: #409eff;
    }
  }

  .clear-icon {
    cursor: pointer;
    color: #909399;

    &:hover {
      color: #409eff;
    }
  }
}

.suggestions-dropdown {
  position: absolute;
  top: 100%;
  left: 0;
  right: 0;
  margin-top: 8px;
  background: rgba(255, 255, 255, 0.98);
  border-radius: 16px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2);
  overflow: hidden;
  z-index: 1000;
}

.suggestions-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  font-size: 14px;
  font-weight: 600;
}

.suggestions-list {
  max-height: 400px;
  overflow-y: auto;
  padding: 8px;
}

.suggestion-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  border-radius: 12px;
  cursor: pointer;
  transition: all 0.2s;

  &:hover {
    background: rgba(64, 158, 255, 0.1);
  }
}

.suggestion-icon {
  flex-shrink: 0;
}

.bookmark-icon {
  width: 32px;
  height: 32px;
  border-radius: 6px;
  object-fit: cover;
  background: white;
}

.bookmark-icon-placeholder {
  width: 32px;
  height: 32px;
  border-radius: 6px;
  background: rgba(64, 158, 255, 0.2);
  display: flex;
  align-items: center;
  justify-content: center;
  color: #409eff;
}

.suggestion-content {
  flex: 1;
  min-width: 0;
}

.suggestion-name {
  font-size: 14px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.suggestion-desc {
  font-size: 12px;
  color: #606266;
  margin-bottom: 6px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.suggestion-tags {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

// 亮色主题样式
.search-box-container.theme-light {
  .search-box-wrapper {
    background: white;
    box-shadow: 0 4px 20px rgba(0, 0, 0, 0.1);
  }

  .suggestions-dropdown {
    background: white;
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.15);
  }

  .suggestion-item {
    &:hover {
      background: rgba(64, 158, 255, 0.08);
    }
  }

  // 确保标签在亮色主题下有合适的背景
  :deep(.el-tag) {
    background-color: rgba(144, 147, 153, 0.1) !important;
    color: #909399 !important;
    border-color: rgba(144, 147, 153, 0.3) !important;
  }
}
</style>
