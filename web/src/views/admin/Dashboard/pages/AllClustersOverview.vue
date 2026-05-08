<template>
  <div>
    <el-row :gutter="20" style="margin-top: 20px">
      <el-col
        :xs="24"
        :sm="12"
        :md="6"
        v-for="stat in allStats"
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
      <el-col :span="24">
        <el-card shadow="hover" class="full-width-card">
          <template #header>
            <div class="card-header">
              <span>集群概览</span>
              <el-button type="primary" link @click="handleRefresh">
                <el-icon><Refresh /></el-icon>
              </el-button>
            </div>
          </template>
          <div v-loading="allLoading">
            <el-table
              :data="clusterOverviewList"
              stripe
              style="width: 100%"
              row-key="id"
              @expand-change="handleExpandChange"
            >
              <el-table-column type="expand" width="50">
                <template #default="{ row }">
                  <div
                    class="nested-node-table"
                    v-loading="nodeLoadingMap[row.id]"
                  >
                    <el-table :data="nodeMap[row.id] || []" stripe size="small">
                      <el-table-column
                        prop="name"
                        label="名称"
                        min-width="160"
                      />
                      <el-table-column prop="roles" label="角色" width="120" />
                      <el-table-column label="状态" width="100">
                        <template #default="{ row: node }">
                          <el-tag
                            :type="
                              node.status === 'Ready' ? 'success' : 'danger'
                            "
                            size="small"
                          >
                            {{ node.status }}
                          </el-tag>
                        </template>
                      </el-table-column>
                      <el-table-column
                        prop="version"
                        label="版本"
                        width="120"
                      />
                      <el-table-column prop="cpu" label="CPU" width="100" />
                      <el-table-column prop="memory" label="内存" width="100" />
                      <el-table-column prop="pods" label="Pod数" width="80" />
                      <el-table-column
                        prop="age"
                        label="运行时间"
                        width="120"
                      />
                    </el-table>
                    <el-empty
                      v-if="
                        nodeMap[row.id] &&
                        nodeMap[row.id]!.length === 0 &&
                        !nodeLoadingMap[row.id]
                      "
                      description="暂无节点信息"
                    />
                  </div>
                </template>
              </el-table-column>
              <el-table-column type="index" label="序号" width="60" />
              <el-table-column prop="name" label="集群名称" min-width="120" />
              <el-table-column
                prop="serverVersion"
                label="版本"
                min-width="140"
              />
              <el-table-column label="节点" width="120">
                <template #default="{ row }">
                  <span
                    :class="
                      row.nodeSummary.notReady > 0
                        ? 'text-warning'
                        : 'text-success'
                    "
                  >
                    {{ row.nodeSummary.ready }}/{{ row.nodeSummary.total }}
                  </span>
                </template>
              </el-table-column>
              <el-table-column label="工作负载" min-width="260">
                <template #default="{ row }">
                  <span
                    >Deploy: {{ row.workloadSummary.deployment }} | Sts:
                    {{ row.workloadSummary.statefulSet }} | DS:
                    {{ row.workloadSummary.daemonSet }} | Job:
                    {{ row.workloadSummary.job }} | CronJob:
                    {{ row.workloadSummary.cronJob }}</span
                  >
                </template>
              </el-table-column>
              <el-table-column label="资源" min-width="260">
                <template #default="{ row }">
                  <span
                    >Pod: {{ row.resourceSummary.pod }} | Svc:
                    {{ row.resourceSummary.service }} | CM:
                    {{ row.resourceSummary.configMap }} | Secret:
                    {{ row.resourceSummary.secret }}</span
                  >
                </template>
              </el-table-column>
              <el-table-column
                prop="namespaceCount"
                label="命名空间"
                width="80"
                align="center"
              />
              <el-table-column label="状态" width="70" align="center">
                <template #default="{ row }">
                  <el-tag
                    :type="row.status === 'online' ? 'success' : 'danger'"
                    size="small"
                  >
                    {{ row.status === "online" ? "在线" : "离线" }}
                  </el-tag>
                </template>
              </el-table-column>
            </el-table>
            <el-empty
              v-if="!allLoading && clusterOverviewList.length === 0"
              description="暂无集群信息"
            />
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, markRaw, onMounted } from "vue";
import {
  Box,
  Connection,
  Folder,
  Monitor,
  Refresh,
} from "@element-plus/icons-vue";
import { getClusterInfoAPI, listNodesAPI } from "@/api/cluster";
import type { ClusterOverviewItem, NodeInfo } from "@/types/cluster";

defineOptions({ name: "AllClustersOverview" });

const emit = defineEmits<{
  (e: "refresh"): void;
}>();

const allLoading = ref(false);
const clusterOverviewList = ref<ClusterOverviewItem[]>([]);

const nodeMap = ref<Record<number, NodeInfo[]>>({});
const nodeLoadingMap = ref<Record<number, boolean>>({});
const expandedRowIds = ref<Set<number>>(new Set());

interface StatItem {
  title: string;
  value: number;
  icon: unknown;
  color: string;
  iconColor: string;
}

const allStats = ref<StatItem[]>([
  {
    title: "集群总数",
    value: 0,
    icon: markRaw(Monitor),
    color: "#e6f7ff",
    iconColor: "#1890ff",
  },
  {
    title: "节点总数",
    value: 0,
    icon: markRaw(Folder),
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

const loadClusterNodes = async (clusterId: number) => {
  if (nodeMap.value[clusterId] !== undefined) return;
  nodeLoadingMap.value[clusterId] = true;
  try {
    const res = await listNodesAPI({
      cluster: String(clusterId),
      page: 1,
      page_size: 100,
    });
    nodeMap.value[clusterId] = res.list || [];
  } catch (error) {
    console.error(`获取集群 ${clusterId} 节点列表失败:`, error);
    nodeMap.value[clusterId] = [];
  } finally {
    nodeLoadingMap.value[clusterId] = false;
  }
};

const handleExpandChange = (
  row: ClusterOverviewItem,
  expandedRows: ClusterOverviewItem[],
) => {
  const isExpanded = expandedRows.some((r) => r.id === row.id);
  if (isExpanded) {
    expandedRowIds.value.add(row.id);
    loadClusterNodes(row.id);
  } else {
    expandedRowIds.value.delete(row.id);
  }
};

const loadData = async () => {
  try {
    allLoading.value = true;
    const res = await getClusterInfoAPI({ cluster: "all" });
    if (res.mode === "all" && res.clusters) {
      clusterOverviewList.value = res.clusters;
      allStats.value[0]!.value = res.total || res.clusters.length;
      let totalNodes = 0;
      let totalWorkloads = 0;
      let totalServices = 0;
      for (const cl of res.clusters) {
        totalNodes += cl.nodeSummary.total;
        totalWorkloads +=
          cl.workloadSummary.deployment +
          cl.workloadSummary.statefulSet +
          cl.workloadSummary.daemonSet +
          cl.workloadSummary.job +
          cl.workloadSummary.cronJob;
        totalServices += cl.resourceSummary.service;
      }
      allStats.value[1]!.value = totalNodes;
      allStats.value[2]!.value = totalWorkloads;
      allStats.value[3]!.value = totalServices;
    }
  } catch (error) {
    console.error("获取全部集群概览失败:", error);
  } finally {
    allLoading.value = false;
  }
};

const handleRefresh = async () => {
  const expanded = expandedRowIds.value;
  for (const id of expanded) {
    nodeLoadingMap.value[id] = true;
  }
  nodeMap.value = {};
  await loadData();
  for (const row of clusterOverviewList.value) {
    if (expanded.has(row.id)) {
      loadClusterNodes(row.id);
    }
  }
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

.text-success {
  color: #52c41a;
}

.text-warning {
  color: #faad14;
}

.nested-node-table {
  padding: 12px 24px;
  background-color: #fafafa;
}
</style>
