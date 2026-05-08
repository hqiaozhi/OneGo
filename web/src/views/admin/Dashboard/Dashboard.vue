<template>
  <div class="dashboard-container">
    <AllClustersOverview v-if="isAllMode" @refresh="handleChildRefresh" />
    <SingleClusterDetail v-else @refresh="handleChildRefresh" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, watch } from "vue";
import { useClusterStore } from "@/stores/cluster";
import AllClustersOverview from "./pages/AllClustersOverview.vue";
import SingleClusterDetail from "./pages/SingleClusterDetail.vue";

defineOptions({ name: "AdminDashboard" });

const clusterStore = useClusterStore();

const isAllMode = computed(() => clusterStore.isAllClustersMode);

const handleChildRefresh = () => {
  // 子组件刷新完成后的回调
};

watch(
  () => clusterStore.currentClusterId,
  (_newVal) => {
    // 切换由子组件各自的 onMounted/watch 处理数据加载
  },
);

onMounted(() => {
  // 数据加载由子组件各自的 onMounted 处理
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
</style>
