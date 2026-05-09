<template>
  <div class="bookmark-grid" :class="{ 'theme-light': isLightTheme }">
    <div v-if="loading" class="loading-state">
      <el-icon class="is-loading" :size="40"><Loading /></el-icon>
      <span>加载中...</span>
    </div>
    
    <template v-else>
      <el-empty v-if="bookmarks.length === 0" description="暂无书签" />
      
      <div v-else class="grid-container">
        <div
          v-for="bookmark in bookmarks"
          :key="bookmark.id"
          class="bookmark-card"
          @click="visitBookmark(bookmark)"
        >
          <div class="bookmark-header">
            <img
              v-if="bookmark.icon"
              :src="bookmark.icon"
              :alt="bookmark.name"
              class="favicon"
              @error="handleIconError"
            />
            <div 
              v-if="bookmark.icon" 
              class="favicon-placeholder" 
              style="display: none;"
            >
              <el-icon><Link /></el-icon>
            </div>
            <div v-else class="favicon-placeholder">
              <el-icon><Link /></el-icon>
            </div>
            <span class="bookmark-name">{{ bookmark.name }}</span>
          </div>
          
          <div class="bookmark-meta">
            <el-tag v-if="bookmark.categoryName" size="small" type="success" effect="dark">
              {{ bookmark.categoryName }}
            </el-tag>
            <span v-if="!bookmark.isPublic" class="private-badge">
              <el-icon size="12"><Lock /></el-icon>
            </span>
          </div>
          
          <div v-if="bookmark.description" class="bookmark-desc">
            {{ bookmark.description }}
          </div>
          
          <div v-if="bookmark.tags" class="bookmark-tags">
            <el-tag
              v-for="(tag, idx) in getTags(bookmark.tags)"
              :key="idx"
              size="small"
              type="info"
            >
              {{ tag }}
            </el-tag>
          </div>
          
          <div class="bookmark-url">{{ bookmark.url }}</div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { Link, Loading, Lock } from "@element-plus/icons-vue";
import { visitBookmarkAPI } from "@/api/bookmark";
import type { Bookmark } from "@/types";

defineProps<{
  bookmarks: Bookmark[];
  loading: boolean;
  isLightTheme?: boolean;
}>();

const getTags = (tagsStr: string) => {
  return tagsStr.split(",").filter((t) => t.trim()).slice(0, 3);
};

const visitBookmark = (bookmark: Bookmark) => {
  window.open(bookmark.url, "_blank");
  visitBookmarkAPI(bookmark.id).catch(() => {});
};

const handleIconError = (e: Event) => {
  const img = e.target as HTMLImageElement;
  img.style.display = "none";
  // 找到父容器，让placeholder显示
  const parent = img.parentElement;
  if (parent) {
    const placeholder = parent.querySelector(".favicon-placeholder");
    if (placeholder) {
      (placeholder as HTMLElement).style.display = "flex";
    }
  }
};
</script>

<style lang="scss" scoped>
.bookmark-grid {
  flex: 1;
}

.loading-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60px;
  color: white;
  gap: 16px;
}

.grid-container {
  margin-top: 30px;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 20px;
}

.bookmark-card {
  background: rgba(255, 255, 255, 0.08);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 12px;
  padding: 20px;
  cursor: pointer;
  transition: all 0.2s;
  backdrop-filter: blur(10px);
  
  &:hover {
    background: rgba(255, 255, 255, 0.12);
    transform: translateY(-2px);
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
  }
}

.bookmark-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 8px;
}

.bookmark-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 10px;
}

.private-badge {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  background: rgba(255, 255, 255, 0.15);
  border-radius: 4px;
  color: rgba(255, 255, 255, 0.7);
}

.favicon {
  width: 32px;
  height: 32px;
  border-radius: 6px;
  object-fit: cover;
  background: white;
}

.favicon-placeholder {
  width: 32px;
  height: 32px;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.2);
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  
  &.hidden {
    display: none;
  }
}

.bookmark-name {
  color: white;
  font-weight: 600;
  font-size: 16px;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.bookmark-desc {
  color: rgba(255, 255, 255, 0.6);
  font-size: 13px;
  margin-bottom: 10px;
  line-height: 1.5;
  display: -webkit-box;
  display: box;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  -webkit-box-orient: vertical;
  box-orient: vertical;
  overflow: hidden;
}

.bookmark-tags {
  display: flex;
  gap: 6px;
  margin-bottom: 10px;
  flex-wrap: wrap;
}

.bookmark-url {
  color: rgba(255, 255, 255, 0.4);
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

// 亮色主题样式
.bookmark-grid.theme-light {
  .loading-state {
    color: #909399;
  }
  
  .bookmark-card {
    background: rgba(255, 255, 255, 0.95);
    border: 1px solid rgba(0, 0, 0, 0.1);
    
    &:hover {
      background: white;
      box-shadow: 0 10px 30px rgba(0, 0, 0, 0.1);
    }
  }
  
  .private-badge {
    background: rgba(0, 0, 0, 0.08);
    color: #909399;
  }
  
  .favicon-placeholder {
    background: rgba(64, 158, 255, 0.15);
    color: #409eff;
  }
  
  .bookmark-name {
    color: #303133;
  }
  
  .bookmark-desc {
    color: #606266;
  }
  
  .bookmark-url {
    color: #909399;
  }
  
  // 确保标签在亮色主题下有合适的背景
  :deep(.el-tag) {
    background-color: rgba(0, 0, 0, 0.05) !important;
    color: #606266 !important;
    border-color: rgba(0, 0, 0, 0.1) !important;
    
    &.el-tag--success {
      background-color: rgba(103, 194, 58, 0.1) !important;
      color: #67c23a !important;
      border-color: rgba(103, 194, 58, 0.3) !important;
    }
    
    &.el-tag--info {
      background-color: rgba(144, 147, 153, 0.1) !important;
      color: #909399 !important;
      border-color: rgba(144, 147, 153, 0.3) !important;
    }
  }
}
</style>
