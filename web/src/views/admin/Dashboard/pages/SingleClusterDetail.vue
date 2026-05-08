<template>
  <div>
    <el-row :gutter="20" style="margin-top: 20px">
      <el-col
        :xs="24"
        :sm="12"
        :md="6"
        v-for="stat in singleStats"
        :key="stat.title"
      >
        <el-card class="stat-card" shadow="hover">
          <div class="stat-content">
            <div class="stat-info">
              <div class="stat-title">{{ stat.title }}</div>
              <div class="stat-value">{{ stat.value }}</div>
            </div>
            <div class="stat-icon" :style="{ backgroundColor: stat.color }">
              <el-icon :size="30" :color="stat.iconColor">
                <component :is="stat.icon" />
              </el-icon>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :xs="24" :md="16">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <span>集群信息</span>
              <el-button type="primary" link @click="handleRefresh">
                <el-icon><Refresh /></el-icon>
              </el-button>
            </div>
          </template>
          <div v-loading="singleLoading">
            <el-descriptions :column="2" border v-if="clusterDetail">
              <el-descriptions-item label="集群名称">{{
                clusterStore.currentClusterName || clusterDetail.name
              }}</el-descriptions-item>
              <el-descriptions-item label="Kubernetes版本">{{
                clusterDetail.serverVersion
              }}</el-descriptions-item>
              <el-descriptions-item label="平台">{{
                clusterDetail.platform
              }}</el-descriptions-item>
              <el-descriptions-item label="命名空间数量">{{
                clusterDetail.namespaceCount
              }}</el-descriptions-item>
              <el-descriptions-item label="节点">
                {{ clusterDetail.nodeSummary?.ready }}/{{
                  clusterDetail.nodeSummary?.total
                }}
                就绪
              </el-descriptions-item>
              <el-descriptions-item label="工作负载">
                Deploy: {{ clusterDetail.workloadSummary?.deployment }} | Sts:
                {{ clusterDetail.workloadSummary?.statefulSet }} | DS:
                {{ clusterDetail.workloadSummary?.daemonSet }} | Job:
                {{ clusterDetail.workloadSummary?.job }} | CronJob:
                {{ clusterDetail.workloadSummary?.cronJob }}
              </el-descriptions-item>
            </el-descriptions>
            <el-empty v-else description="暂无集群信息" />
          </div>
        </el-card>
      </el-col>

      <el-col :xs="24" :md="8">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <span>快速操作</span>
            </div>
          </template>
          <div class="quick-actions">
            <el-button
              type="primary"
              @click="router.push('/admin/workloads/pods')"
            >
              <el-icon><Box /></el-icon>
              查看Pods
            </el-button>
            <el-button
              type="success"
              @click="router.push('/admin/network/services')"
            >
              <el-icon><Connection /></el-icon>
              查看Services
            </el-button>
            <el-button
              type="warning"
              @click="router.push('/admin/workloads/deployments')"
            >
              <el-icon><Collection /></el-icon>
              查看Deployments
            </el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :span="24">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <span>集群事件</span>
              <el-button
                type="primary"
                link
                @click="router.push('/admin/cluster/events')"
              >
                查看全部
              </el-button>
            </div>
          </template>
          <div v-loading="eventLoading">
            <el-table :data="eventList" stripe style="width: 100%">
              <el-table-column prop="name" label="名称" width="200" />
              <el-table-column prop="type" label="类型" width="100">
                <template #default="{ row }">
                  <el-tag :type="row.type === 'Normal' ? 'success' : 'warning'">
                    {{ row.type }}
                  </el-tag>
                </template>
              </el-table-column>
              <el-table-column prop="reason" label="原因" width="150" />
              <el-table-column prop="message" label="消息" />
              <el-table-column prop="age" label="时间" width="150" />
            </el-table>
            <el-empty
              v-if="!eventLoading && eventList.length === 0"
              description="暂无事件"
            />
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, markRaw, onMounted } from "vue";
import { useRouter } from "vue-router";
import {
  Box,
  Connection,
  Collection,
  Folder,
  Monitor,
  Refresh,
} from "@element-plus/icons-vue";
import { getClusterInfoAPI } from "@/api/cluster";
import { useClusterStore } from "@/stores/cluster";
import type {
  EventInfo,
  NodeSummaryInfo,
  WorkloadSummaryInfo,
  ResourceSummaryInfo,
} from "@/types/cluster";

defineOptions({ name: "SingleClusterDetail" });

const emit = defineEmits<{
  (e: "refresh"): void;
}>();

const router = useRouter();
const clusterStore = useClusterStore();

const singleLoading = ref(false);
const eventLoading = ref(false);

const clusterDetail = ref<{
  name?: string;
  serverVersion?: string;
  platform?: string;
  nodeSummary?: NodeSummaryInfo;
  workloadSummary?: WorkloadSummaryInfo;
  resourceSummary?: ResourceSummaryInfo;
  namespaceCount?: number;
} | null>(null);
const eventList = ref<EventInfo[]>([]);

interface StatItem {
  title: string;
  value: number;
  icon: unknown;
  color: string;
  iconColor: string;
}

const singleStats = ref<StatItem[]>([
  {
    title: "命名空间",
    value: 0,
    icon: markRaw(Folder),
    color: "#e6f7ff",
    iconColor: "#1890ff",
  },
  {
    title: "节点",
    value: 0,
    icon: markRaw(Monitor),
    color: "#f6ffed",
    iconColor: "#52c41a",
  },
  {
    title: "工作负载",
    value: 0,
    icon: markRaw(Box),
    color: "#fff7e6",
    iconColor: "#fa8c16",
  },
  {
    title: "Services",
    value: 0,
    icon: markRaw(Connection),
    color: "#f9f0ff",
    iconColor: "#722ed1",
  },
]);

const loadData = async () => {
  let clusterId = clusterStore.currentClusterId;
  if (!clusterId || clusterStore.isAllClustersMode) {
    if (clusterStore.clusterList.length > 0) {
      clusterId = String(clusterStore.clusterList[0]!.id);
    } else {
      return;
    }
  }
  try {
    singleLoading.value = true;
    const res = await getClusterInfoAPI({
      cluster: clusterId,
    });
    if (res.mode === "single") {
      clusterDetail.value = {
        name: res.name,
        serverVersion: res.serverVersion,
        platform: res.platform,
        nodeSummary: res.nodeSummary,
        workloadSummary: res.workloadSummary,
        resourceSummary: res.resourceSummary,
        namespaceCount: res.namespaceCount,
      };
      singleStats.value[0]!.value = res.namespaceCount || 0;
      singleStats.value[1]!.value = res.nodeSummary?.total || 0;
      const wl = res.workloadSummary;
      singleStats.value[2]!.value = wl
        ? wl.deployment + wl.statefulSet + wl.daemonSet + wl.job + wl.cronJob
        : 0;
      singleStats.value[3]!.value = res.resourceSummary?.service || 0;
      eventList.value = res.events || [];
    }
  } catch (error) {
    console.error("获取集群详情失败:", error);
  } finally {
    singleLoading.value = false;
  }
};

const handleRefresh = async () => {
  await loadData();
  emit("refresh");
};

onMounted(() => {
  loadData();
});
</script>

<style scoped lang="scss">
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.stat-card {
  margin-bottom: 20px;

  .stat-content {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .stat-info {
    .stat-title {
      font-size: 14px;
      color: #666;
      margin-bottom: 8px;
    }

    .stat-value {
      font-size: 28px;
      font-weight: bold;
      color: #333;
    }
  }

  .stat-icon {
    width: 60px;
    height: 60px;
    border-radius: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
  }
}

.quick-actions {
  display: flex;
  flex-direction: column;
  gap: 12px;

  .el-button {
    justify-content: flex-start;
  }
}
</style>
