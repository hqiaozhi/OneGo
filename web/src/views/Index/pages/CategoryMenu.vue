<template>
  <div class="category-menu" :class="{ 'theme-light': isLightTheme }">
    <div class="category-list">
      <div
        class="category-item"
        :class="{ active: selectedCategoryId === null }"
        @click="selectCategory(null)"
      >
        <el-icon><FolderOpened /></el-icon>
        <span>最近</span>
      </div>
      
      <div
        v-for="category in categories"
        :key="category.id"
        class="category-item"
        :class="{ active: selectedCategoryId === category.id }"
        @click="selectCategory(category.id)"
      >
        <el-icon><Folder /></el-icon>
        <span class="category-name">{{ category.name }}</span>
        <span class="category-count">{{ getCategoryCount(category.id) }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { FolderOpened, Folder } from "@element-plus/icons-vue";
import type { Category } from "@/types";
import type { Bookmark } from "@/types";

const props = defineProps<{
  categories: Category[];
  bookmarks: Bookmark[];
  selectedCategoryId: number | null;
  isLightTheme?: boolean;
}>();

const emit = defineEmits<{
  (e: "select", categoryId: number | null): void;
}>();

const getCategoryCount = (categoryId: number) => {
  return props.bookmarks.filter((b) => b.categoryId === categoryId).length;
};

const selectCategory = (categoryId: number | null) => {
  emit("select", categoryId);
};
</script>

<style lang="scss" scoped>
.category-menu {
  background: rgba(255, 255, 255, 0.12);
  backdrop-filter: blur(12px);
  border-radius: 10px;
  padding: 8px 8px 8px 0;
  border: 1px solid rgba(255, 255, 255, 0.18);
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
  max-height: calc(100vh - 200px);
  display: flex;
  flex-direction: column;
  overflow: visible;
}

.category-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
  overflow-y: auto;
  overflow-x: visible;
  flex: 1;
  padding: 0 4px 0 8px;
  
  &::-webkit-scrollbar {
    width: 6px;
  }
  
  &::-webkit-scrollbar-track {
    background: transparent;
  }
  
  &::-webkit-scrollbar-thumb {
    background: transparent;
    border-radius: 3px;
  }
  
  &:hover::-webkit-scrollbar-thumb {
    background: rgba(255, 255, 255, 0.3);
  }
  
  &:hover::-webkit-scrollbar-track {
    background: rgba(255, 255, 255, 0.1);
  }
}

.category-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px 8px 8px;
  border-radius: 0 6px 6px 0;
  cursor: pointer;
  color: rgba(255, 255, 255, 0.85);
  transition: all 0.2s;
  position: relative;
  flex-shrink: 0;
  
  &:hover {
    background: rgba(255, 255, 255, 0.15);
    transform: translateX(2px);
  }
  
  &.active {
    background: rgba(64, 158, 255, 0.35);
    color: white;
    
    &::before {
      content: '';
      position: absolute;
      left: 0;
      top: 0;
      bottom: 0;
      width: 3px;
      background: #409eff;
      border-radius: 0 6px 6px 0;
      z-index: 10;
    }
  }
  
  .category-name {
    flex: 1;
    font-size: 13px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  
  .category-count {
    background: rgba(255, 255, 255, 0.15);
    padding: 2px 8px;
    border-radius: 10px;
    font-size: 11px;
    flex-shrink: 0;
    color: rgba(255, 255, 255, 0.7);
  }
}

// 亮色主题样式
.category-menu.theme-light {
  background: rgba(255, 255, 255, 0.95);
  border: 1px solid rgba(0, 0, 0, 0.08);
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  
  .category-list {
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
  
  .category-item {
    color: #606266;
    
    &:hover {
      background: rgba(0, 0, 0, 0.06);
    }
    
    &.active {
      background: rgba(64, 158, 255, 0.12);
      color: #409eff;
      
      &::before {
        background: #409eff;
      }
    }
    
    .category-count {
      background: rgba(0, 0, 0, 0.08);
      color: #909399;
    }
  }
}
</style>
