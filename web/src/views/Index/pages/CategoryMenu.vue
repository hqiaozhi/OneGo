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
  padding: 8px;
  border: 1px solid rgba(255, 255, 255, 0.18);
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
}

.category-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.category-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 6px;
  cursor: pointer;
  color: rgba(255, 255, 255, 0.85);
  transition: all 0.2s;
  position: relative;
  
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
