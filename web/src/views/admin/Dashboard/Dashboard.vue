<template>
  <div class="dashboard-container">
    <el-row :gutter="20" class="stat-cards">
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-icon users-icon">
              <el-icon><User /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">
                {{ overviewData?.stats?.totalUsers || 0 }}
              </div>
              <div class="stat-label">用户总数</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-icon bookmarks-icon">
              <el-icon><Star /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">
                {{ overviewData?.stats?.totalBookmarks || 0 }}
              </div>
              <div class="stat-label">书签总数</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-icon categories-icon">
              <el-icon><Folder /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">
                {{ overviewData?.stats?.totalCategories || 0 }}
              </div>
              <div class="stat-label">分类总数</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-content">
            <div class="stat-icon visits-icon">
              <el-icon><View /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">
                {{ overviewData?.stats?.totalVisitCount || 0 }}
              </div>
              <div class="stat-label">总访问次数</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :xs="24" :lg="12">
        <el-card shadow="hover" class="section-card">
          <template #header>
            <div class="card-header">
              <span>Git 同步状态</span>
            </div>
          </template>
          <div class="git-status">
            <div class="status-item">
              <span class="status-label">同步状态：</span>
              <el-tag
                :type="overviewData?.gitStatus?.synced ? 'success' : 'warning'"
              >
                {{ overviewData?.gitStatus?.synced ? "已同步" : "未同步" }}
              </el-tag>
            </div>
            <div class="status-item">
              <span class="status-label">状态详情：</span>
              <span class="status-text">{{
                overviewData?.gitStatus?.status || "暂无"
              }}</span>
            </div>
            <div class="status-item">
              <span class="status-label">最后同步：</span>
              <span class="status-text">{{
                overviewData?.gitStatus?.lastSync || "未同步过"
              }}</span>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :lg="12">
        <el-card shadow="hover" class="section-card">
          <template #header>
            <div class="card-header">
              <span>统计详情</span>
            </div>
          </template>
          <el-descriptions :column="1" border>
            <el-descriptions-item label="公开书签数">
              {{ overviewData?.stats?.publicBookmarks || 0 }}
            </el-descriptions-item>
            <el-descriptions-item label="私有书签数">
              {{
                (overviewData?.stats?.totalBookmarks || 0) -
                (overviewData?.stats?.publicBookmarks || 0)
              }}
            </el-descriptions-item>
          </el-descriptions>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :xs="24" :lg="12">
        <el-card shadow="hover" class="section-card">
          <template #header>
            <div class="card-header">
              <span>最近书签</span>
            </div>
          </template>
          <div class="bookmark-list">
            <div
              v-if="!overviewData?.recentBookmarks?.length"
              class="empty-state"
            >
              <el-empty description="暂无书签" />
            </div>
            <div v-else>
              <div
                v-for="bookmark in overviewData?.recentBookmarks"
                :key="bookmark.id"
                class="bookmark-item"
                @click="handleBookmarkClick(bookmark.url)"
              >
                <div class="bookmark-icon">
                  <img v-if="bookmark.icon" :src="bookmark.icon" alt="" />
                  <el-icon v-else><Link /></el-icon>
                </div>
                <div class="bookmark-info">
                  <div class="bookmark-name">{{ bookmark.name }}</div>
                  <div class="bookmark-meta">
                    <span class="meta-item">
                      <el-icon><View /></el-icon>
                      {{ bookmark.visitCount }}
                    </span>
                    <span class="meta-item">{{
                      formatDate(bookmark.createdAt)
                    }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :lg="12">
        <el-card shadow="hover" class="section-card">
          <template #header>
            <div class="card-header">
              <span>热门书签</span>
            </div>
          </template>
          <div class="bookmark-list">
            <div
              v-if="!overviewData?.popularBookmarks?.length"
              class="empty-state"
            >
              <el-empty description="暂无书签" />
            </div>
            <div v-else>
              <div
                v-for="bookmark in overviewData?.popularBookmarks"
                :key="bookmark.id"
                class="bookmark-item"
                @click="handleBookmarkClick(bookmark.url)"
              >
                <div class="bookmark-icon">
                  <img v-if="bookmark.icon" :src="bookmark.icon" alt="" />
                  <el-icon v-else><Link /></el-icon>
                </div>
                <div class="bookmark-info">
                  <div class="bookmark-name">{{ bookmark.name }}</div>
                  <div class="bookmark-meta">
                    <span class="meta-item">
                      <el-icon><View /></el-icon>
                      {{ bookmark.visitCount }}
                    </span>
                    <span class="meta-item">{{
                      formatDate(bookmark.createdAt)
                    }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import { getOverviewAPI } from "@/api/overview";
import type { OverviewResult } from "@/types/overview";
import { User, Star, Folder, View, Link } from "@element-plus/icons-vue";

defineOptions({ name: "AdminDashboard" });

const overviewData = ref<OverviewResult | null>(null);

const loadOverview = async () => {
  try {
    const data = await getOverviewAPI();
    overviewData.value = data;
  } catch (error) {
    console.error("加载概览数据失败", error);
  }
};

const formatDate = (dateStr: string) => {
  if (!dateStr) return "";
  const date = new Date(dateStr);
  return date.toLocaleString("zh-CN", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });
};

const handleBookmarkClick = (url: string) => {
  if (url) {
    window.open(url, "_blank");
  }
};

onMounted(() => {
  loadOverview();
});
</script>

<style scoped lang="scss">
.dashboard-container {
  padding: 20px;
  height: 100%;
  box-sizing: border-box;
  overflow-y: auto;
  background-color: #f5f7fa;
}

.stat-cards {
  .stat-card {
    .stat-content {
      display: flex;
      align-items: center;
      gap: 16px;

      .stat-icon {
        width: 56px;
        height: 56px;
        border-radius: 12px;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: 28px;
        color: white;

        &.users-icon {
          background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
        }

        &.bookmarks-icon {
          background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
        }

        &.categories-icon {
          background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
        }

        &.visits-icon {
          background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%);
        }
      }

      .stat-info {
        .stat-value {
          font-size: 28px;
          font-weight: bold;
          color: #303133;
          line-height: 1.2;
        }

        .stat-label {
          font-size: 14px;
          color: #909399;
          margin-top: 4px;
        }
      }
    }
  }
}

.section-card {
  .card-header {
    font-size: 16px;
    font-weight: 600;
    color: #303133;
  }

  .git-status {
    .status-item {
      display: flex;
      align-items: center;
      padding: 8px 0;

      .status-label {
        font-size: 14px;
        color: #606266;
        min-width: 80px;
      }

      .status-text {
        font-size: 14px;
        color: #303133;
      }
    }
  }

  .bookmark-list {
    .empty-state {
      padding: 20px 0;
    }

    .bookmark-item {
      display: flex;
      align-items: center;
      gap: 12px;
      padding: 12px 0;
      border-bottom: 1px solid #ebeef5;
      cursor: pointer;
      transition: background-color 0.2s;
      border-radius: 4px;

      &:hover {
        background-color: #f5f7fa;
      }

      &:last-child {
        border-bottom: none;
      }

      .bookmark-icon {
        width: 40px;
        height: 40px;
        border-radius: 8px;
        background: #f5f7fa;
        display: flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;
        color: #909399;
        font-size: 20px;

        img {
          width: 100%;
          height: 100%;
          object-fit: contain;
        }
      }

      .bookmark-info {
        flex: 1;
        min-width: 0;

        .bookmark-name {
          font-size: 14px;
          color: #303133;
          white-space: nowrap;
          overflow: hidden;
          text-overflow: ellipsis;
        }

        .bookmark-meta {
          display: flex;
          gap: 16px;
          margin-top: 4px;

          .meta-item {
            font-size: 12px;
            color: #909399;
            display: flex;
            align-items: center;
            gap: 4px;
          }
        }
      }
    }
  }
}

:deep(.el-card__body) {
  padding: 20px;
}
</style>
