<template>
  <div class="category-menu" :class="{ 'theme-light': isLightTheme }">
    <div class="category-header">
      <h3 class="category-title">分类导航</h3>
    </div>
    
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
        <span>{{ category.name }}</span>
        <span class="count">{{ getCategoryCount(category.id) }}</span>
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
  background: rgba(255, 255, 255, 0.1);
  backdrop-filter: blur(10px);
  border-radius: 12px;
  padding: 16px;
  border: 1px solid rgba(255, 255, 255, 0.15);
}

.category-header {
  margin-bottom: 12px;
  padding-bottom: 12px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
}

.category-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: white;
}

.category-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.category-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 8px;
  cursor: pointer;
  color: rgba(255, 255, 255, 0.8);
  
  &:hover {
    background: rgba(255, 255, 255, 0.1);
  }
  
  &.active {
    background: rgba(64, 158, 255, 0.3);
    color: white;
  }
  
  span {
    flex: 1;
    font-size: 14px;
  }
  
  .count {
    flex: 0;
    background: rgba(255, 255, 255, 0.15);
    padding: 2px 8px;
    border-radius: 10px;
    font-size: 12px;
  }
}

// 亮色主题样式
.category-menu.theme-light {
  background: rgba(255, 255, 255, 0.9);
  border: 1px solid rgba(0, 0, 0, 0.1);
  
  .category-header {
    border-bottom-color: rgba(0, 0, 0, 0.1);
  }
  
  .category-title {
    color: #303133;
  }
  
  .category-item {
    color: #606266;
    
    &:hover {
      background: rgba(0, 0, 0, 0.05);
    }
    
    &.active {
      background: rgba(64, 158, 255, 0.15);
      color: #409eff;
    }
    
    .count {
      background: rgba(0, 0, 0, 0.08);
      color: #909399;
    }
  }
}
</style>
