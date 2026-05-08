<template>
  <div class="header-nav">
    <div class="header-left">
      <div class="menu-toggle" @click="toggleSidebar">
        <el-icon>
          <Expand v-if="isSidebarCollapsed" />
          <Fold v-else />
        </el-icon>
      </div>
      <div class="cluster-selector">
        <span class="selector-label">集群</span>
        <el-select
          v-model="selectedClusterId"
          placeholder="选择集群"
          size="small"
          style="width: 180px"
          @change="handleClusterChange"
        >
          <el-option v-if="isOverviewPage" key="all" label="all" value="all" />
          <el-option
            v-for="cluster in clusterList"
            :key="cluster.id"
            :label="cluster.name"
            :value="String(cluster.id)"
          />
        </el-select>
      </div>

      <div class="namespace-selector" v-if="showNamespaceSelector">
        <span class="selector-label">命名空间</span>
        <el-select
          v-model="selectedNamespace"
          placeholder="选择命名空间"
          size="small"
          style="width: 150px"
          @change="handleNamespaceChange"
        >
          <el-option
            v-for="ns in namespaceOptions"
            :key="ns.name"
            :label="ns.name"
            :value="ns.name"
          />
        </el-select>
      </div>
    </div>

    <div class="header-right">
      <UserMenu />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch, onMounted } from "vue";
import { useRoute } from "vue-router";
import { Fold, Expand } from "@element-plus/icons-vue";
import UserMenu from "@/components/common/UserMenu.vue";
import { useClusterStore } from "@/stores/cluster";
import { useUserStore } from "@/stores/user";
import { listNamespacesAPI } from "@/api/cluster";
import { getMyClustersAPI, listClustersAPI } from "@/api/cluster-admin";

interface Props {
  isSidebarCollapsed?: boolean;
}

withDefaults(defineProps<Props>(), {
  isSidebarCollapsed: false,
});

const emit = defineEmits<{
  (e: "toggle-sidebar"): void;
}>();

const route = useRoute();
const clusterStore = useClusterStore();
const userStore = useUserStore();

const selectedClusterId = ref<string>("");
const selectedNamespace = ref(clusterStore.currentNamespace || "all");

const clusterList = ref<Array<{ id: number; name: string }>>([]);
const namespaceOptions = computed(() => clusterStore.namespaceOptions);

const isOverviewPage = computed(() => route.path === "/admin");

const showNamespaceSelector = computed(() => {
  const path = route.path;
  const isNamespacedResource =
    path.startsWith("/admin/workloads") ||
    path.startsWith("/admin/network") ||
    path.startsWith("/admin/config") ||
    path === "/admin/storage/pvcs";
  const isRBAC = path.startsWith("/admin/rbac");
  return isNamespacedResource || isRBAC;
});

const loadClusters = async () => {
  try {
    let clusters: Array<{ id: number; name: string }> = [];

    const isAdmin = userStore.userInfo?.is_admin;

    if (isAdmin) {
      const res = await listClustersAPI({ page: 1, page_size: 100 });
      clusters = (res.list || []).map((c) => ({ id: c.id, name: c.name }));
    } else {
      const res = await getMyClustersAPI();
      clusters = (res.clusters || []).map((c) => ({ id: c.id, name: c.name }));
    }

    clusterList.value = clusters;
    clusterStore.setClusterList(clusters);

    if (clusters.length > 0) {
      if (!selectedClusterId.value) {
        if (isOverviewPage.value) {
          selectedClusterId.value = "all";
          clusterStore.setCurrentCluster({ id: "all", name: "全部集群" });
        } else {
          const firstCluster = clusters[0];
          if (firstCluster) {
            selectedClusterId.value = String(firstCluster.id);
            clusterStore.setCurrentCluster(firstCluster);
          }
        }
      }
      loadNamespaces();
    } else {
      selectedClusterId.value = "";
      selectedNamespace.value = "all";
      clusterStore.setClusterList([]);
    }
  } catch (error) {
    console.error("获取集群列表失败:", error);
    clusterList.value = [];
  }
};

const loadNamespaces = async () => {
  if (!selectedClusterId.value || selectedClusterId.value === "all") {
    selectedNamespace.value = "all";
    return;
  }
  try {
    const res = await listNamespacesAPI({
      cluster: String(selectedClusterId.value),
      page: 1,
      page_size: 100,
    });
    const namespaces = res.list || [];
    clusterStore.setNamespaceList(namespaces);

    if (
      selectedNamespace.value !== "all" &&
      !namespaces.find((ns) => ns.name === selectedNamespace.value)
    ) {
      selectedNamespace.value = "all";
    }
  } catch (error) {
    console.error("获取命名空间列表失败:", error);
    selectedNamespace.value = "all";
  }
};

const handleClusterChange = (value: string) => {
  if (value === "all") {
    clusterStore.setCurrentCluster({ id: "all", name: "全部集群" });
    selectedNamespace.value = "all";
  } else {
    const cluster = clusterList.value.find((c) => String(c.id) === value);
    if (cluster) {
      clusterStore.setCurrentCluster(cluster);
      selectedNamespace.value = "all";
      loadNamespaces();
    }
  }
};

const handleNamespaceChange = (value: string) => {
  selectedNamespace.value = value;
  clusterStore.setCurrentNamespace(value);
};

const toggleSidebar = () => {
  emit("toggle-sidebar");
};

watch(
  () => route.path,
  (newPath) => {
    const isOverview = newPath === "/admin";
    if (
      !isOverview &&
      clusterStore.currentClusterId === "all" &&
      clusterList.value.length > 0
    ) {
      const firstCluster = clusterList.value[0];
      if (firstCluster) {
        selectedClusterId.value = String(firstCluster.id);
        clusterStore.setCurrentCluster(firstCluster);
      }
    }
    selectedNamespace.value = clusterStore.currentNamespace || "all";
  },
);

watch(
  () => clusterStore.currentClusterId,
  (newVal) => {
    selectedClusterId.value = newVal || "";
  },
);

onMounted(() => {
  if (clusterStore.currentClusterId) {
    selectedClusterId.value = clusterStore.currentClusterId;
  }
  if (clusterStore.clusterList.length > 0) {
    clusterList.value = clusterStore.clusterList;
  }
  loadClusters();
});
</script>

<style scoped lang="scss">
.header-nav {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 38px;
  background-color: #121213;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);

  .header-left {
    display: flex;
    align-items: center;
    gap: 16px;

    .menu-toggle {
      display: flex;
      align-items: center;
      justify-content: center;
      width: 40px;
      height: 40px;
      cursor: pointer;
      transition: background-color 0.2s;
      border-radius: 4px;
      color: #ffffff;

      &:hover {
        background-color: #181818;
      }
    }

    .cluster-selector,
    .namespace-selector {
      display: flex;
      align-items: center;
      gap: 8px;

      .selector-label {
        color: #ffffff;
        font-size: 13px;
        white-space: nowrap;
      }

      :deep(.el-input__wrapper) {
        background-color: #181818;
        border-color: #333;
        box-shadow: none;

        &:hover {
          border-color: #409eff;
        }
      }

      :deep(.el-input__inner) {
        color: #ffffff;

        &::placeholder {
          color: #999;
        }
      }
    }
  }

  .header-right {
    display: flex;
    align-items: center;
    gap: 16px;
  }
}
</style>
