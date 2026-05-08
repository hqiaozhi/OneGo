<template>
  <div class="sidebar-menu" :class="{ collapsed: collapsed }">
    <div class="sidebar-header" v-if="!collapsed">
      <div class="logo" v-if="logo">
        <img :src="logo" alt="Logo" class="logo-img" />
      </div>
      <div class="title">{{ title }}</div>
    </div>

    <el-menu
      :default-active="activeIndex"
      :collapse="collapsed"
      :collapse-transition="false"
      :unique-opened="uniqueOpened"
      :router="false"
      class="menu"
    >
      <template v-for="item in filteredMenuItems" :key="item.index">
        <el-sub-menu
          v-if="item.children && item.children.length > 0"
          :index="item.index"
        >
          <template #title>
            <el-icon v-if="item.icon">
              <component :is="getIconComponent(item.icon)" />
            </el-icon>
            <span>{{ item.title }}</span>
          </template>
          <el-menu-item
            v-for="child in item.children"
            :key="child.index"
            :index="child.index"
            @click="handleMenuItemClick(child)"
          >
            <el-icon v-if="child.icon">
              <component :is="getIconComponent(child.icon)" />
            </el-icon>
            <template #title>{{ child.title }}</template>
          </el-menu-item>
        </el-sub-menu>

        <el-menu-item
          v-else
          :index="item.index"
          @click="handleMenuItemClick(item)"
        >
          <el-icon v-if="item.icon">
            <component :is="getIconComponent(item.icon)" />
          </el-icon>
          <template #title>{{ item.title }}</template>
        </el-menu-item>
      </template>
    </el-menu>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useUserStore } from "@/stores/user";
import type { MenuItem, Props } from "@/types/menu";
import {
  Fold,
  Expand,
  HomeFilled,
  User,
  Setting,
  Document,
  DocumentCopy,
  DataLine,
  Search,
  Bell,
  Monitor,
  Folder,
  Switch,
  MostlyCloudy,
  Collection,
  Star,
  Warning,
  List,
  Box,
  Picture,
  FolderOpened,
  Connection,
  Tickets,
  House,
  InfoFilled,
  VideoCamera,
  Key,
} from "@element-plus/icons-vue";

const props = withDefaults(defineProps<Props>(), {
  title: "OneGo",
  logo: "",
  menuItems: () => [],
  uniqueOpened: true,
  enableRouter: true,
  collapsed: false,
});

const route = useRoute();
const router = useRouter();
const userStore = useUserStore();

const activeIndex = ref("/admin");

watch(
  () => route.path,
  (newPath) => {
    activeIndex.value = newPath;
  },
  { immediate: true },
);

const iconMap = {
  HomeFilled,
  User,
  Setting,
  Document,
  DocumentCopy,
  DataLine,
  Fold,
  Expand,
  Search,
  Bell,
  Monitor,
  Folder,
  Switch,
  MostlyCloudy,
  Collection,
  Star,
  Warning,
  List,
  Box,
  Picture,
  FolderOpened,
  Connection,
  Tickets,
  House,
  InfoFilled,
  VideoCamera,
  Key,
};

const getIconComponent = (iconName?: string) => {
  if (!iconName) return null;
  return iconMap[iconName as keyof typeof iconMap] || null;
};

const hasPermission = (permission?: string, roles?: string[]): boolean => {
  if (!permission && (!roles || roles.length === 0)) return true;
  if (!userStore.userInfo) return false;

  if (roles && roles.length > 0) {
    const isAdmin = userStore.userInfo.is_admin;
    if (roles.includes("admin") && !isAdmin) {
      return false;
    }
  }

  return true;
};

const defaultMenuItems = computed<MenuItem[]>(() => [
  {
    index: "/admin",
    title: "概览",
    icon: "HomeFilled",
    route: "/admin",
  },
  {
    index: "/admin/cluster",
    title: "集群",
    icon: "Monitor",
    route: "/admin/cluster/namespaces",
    children: [
      {
        index: "/admin/cluster/nodes",
        title: "Nodes",
        route: "/admin/cluster/nodes",
      },
      {
        index: "/admin/cluster/namespaces",
        title: "Namespaces",
        route: "/admin/cluster/namespaces",
      },
      {
        index: "/admin/cluster/events",
        title: "Events",
        route: "/admin/cluster/events",
      },
      {
        index: "/admin/cluster/crds",
        title: "CRD",
        route: "/admin/cluster/crds",
      },
    ],
  },
  {
    index: "/admin/workloads",
    title: "工作负载",
    icon: "Box",
    route: "/admin/workloads/pods",
    children: [
      {
        index: "/admin/workloads/pods",
        title: "Pods",
        route: "/admin/workloads/pods",
      },
      {
        index: "/admin/workloads/deployments",
        title: "Deployments",
        route: "/admin/workloads/deployments",
      },
      {
        index: "/admin/workloads/daemonsets",
        title: "DaemonSets",
        route: "/admin/workloads/daemonsets",
      },
      {
        index: "/admin/workloads/statefulsets",
        title: "StatefulSets",
        route: "/admin/workloads/statefulsets",
      },
      {
        index: "/admin/workloads/replicasets",
        title: "ReplicaSets",
        route: "/admin/workloads/replicasets",
      },
      {
        index: "/admin/workloads/jobs",
        title: "Jobs",
        route: "/admin/workloads/jobs",
      },
      {
        index: "/admin/workloads/cronjobs",
        title: "CronJobs",
        route: "/admin/workloads/cronjobs",
      },
    ],
  },
  {
    index: "/admin/network",
    title: "服务发现",
    icon: "Connection",
    route: "/admin/network/services",
    children: [
      {
        index: "/admin/network/services",
        title: "Services",
        route: "/admin/network/services",
      },
      {
        index: "/admin/network/ingresses",
        title: "Ingresses",
        route: "/admin/network/ingresses",
      },
      {
        index: "/admin/network/endpoints",
        title: "Endpoints",
        route: "/admin/network/endpoints",
      },
      {
        index: "/admin/network/networkpolicies",
        title: "NetworkPolicies",
        route: "/admin/network/networkpolicies",
      },
    ],
  },
  {
    index: "/admin/config",
    title: "配置管理",
    icon: "Document",
    route: "/admin/config/configmaps",
    children: [
      {
        index: "/admin/config/configmaps",
        title: "ConfigMaps",
        route: "/admin/config/configmaps",
      },
      {
        index: "/admin/config/secrets",
        title: "Secrets",
        route: "/admin/config/secrets",
      },
      {
        index: "/admin/config/hpas",
        title: "HPAs",
        route: "/admin/config/hpas",
      },
      {
        index: "/admin/config/limitranges",
        title: "LimitRanges",
        route: "/admin/config/limitranges",
      },
      {
        index: "/admin/config/resourcequotas",
        title: "ResourceQuotas",
        route: "/admin/config/resourcequotas",
      },
    ],
  },
  {
    index: "/admin/storage",
    title: "存储管理",
    icon: "Folder",
    route: "/admin/storage/pvcs",
    children: [
      {
        index: "/admin/storage/pvcs",
        title: "PVCs",
        route: "/admin/storage/pvcs",
      },
      {
        index: "/admin/storage/pvs",
        title: "PVs",
        route: "/admin/storage/pvs",
      },
      {
        index: "/admin/storage/storageclasses",
        title: "StorageClasses",
        route: "/admin/storage/storageclasses",
      },
    ],
  },
  {
    index: "/admin/settings",
    title: "系统设置",
    icon: "Setting",
    route: "/admin/settings",
    children: [
      {
        index: "/admin/settings/user",
        title: "用户管理",
        route: "/admin/settings/user",
      },
      {
        index: "/admin/settings/totp",
        title: "两步验证",
        route: "/admin/settings/totp",
      },
      {
        index: "/admin/settings/cluster",
        title: "集群管理",
        route: "/admin/settings/cluster",
        roles: ["admin"],
      },
      {
        index: "/admin/settings/rbac",
        title: "权限管理",
        route: "/admin/settings/rbac",
        roles: ["admin"],
      },
    ],
  },
]);

const mergedMenuItems = computed(() => {
  return props.menuItems.length > 0 ? props.menuItems : defaultMenuItems.value;
});

const filteredMenuItems = computed(() => {
  const items = mergedMenuItems.value;
  const filterItems = (menuItems: MenuItem[]): MenuItem[] => {
    return menuItems.filter((item) => {
      if (!hasPermission(item.permission, item.roles)) {
        return false;
      }
      if (item.children && item.children.length > 0) {
        item.children = filterItems(item.children);
      }
      return true;
    });
  };
  return filterItems(items);
});

const handleMenuItemClick = (item: MenuItem) => {
  activeIndex.value = item.index;
  nextTick(() => {
    if (item.route) {
      router.push(item.route);
    }
  });
};
</script>

<style scoped lang="scss">
.sidebar-menu {
  display: flex;
  flex-direction: column;
  height: 100%;
  background-color: #121213;
  border-right: 1px solid #121213;
  color: #ffffff;
  transition: width 0.3s ease;
  width: 150px;

  &.collapsed {
    width: 64px;
  }

  .sidebar-header {
    display: flex;
    align-items: center;
    height: 38px;
    margin: 0 auto;

    .logo-img {
      height: 32px;
      margin-right: 10px;
    }

    .title {
      font-size: 18px;
      font-weight: 600;
      color: #ffffff;
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
    }
  }

  .menu {
    flex: 1;
    overflow-y: auto;
    overflow-x: hidden;
    border-right: none;
    background-color: #121213;
    color: #ffffff;

    &::-webkit-scrollbar {
      width: 4px;
    }

    &::-webkit-scrollbar-track {
      background: #121213;
    }

    &::-webkit-scrollbar-thumb {
      background: #3a3a3a;
      border-radius: 2px;
    }

    &::-webkit-scrollbar-thumb:hover {
      background: #555555;
    }

    --el-menu-text-color: #ffffff;
    --el-menu-active-color: #409eff;
    --el-menu-hover-text-color: #ffffff;
    --el-menu-bg-color: #121213;
    --el-menu-hover-bg-color: rgba(255, 255, 255, 0.1);
    --el-menu-active-bg-color: rgba(255, 255, 255, 0.1);

    &:deep(.el-menu-item),
    &:deep(.el-sub-menu__title),
    &:deep(.el-menu-item:hover),
    &:deep(.el-sub-menu__title:hover) {
      color: #ffffff;

      .el-icon {
        color: #ffffff;
      }

      > span {
        color: #ffffff;
      }
    }

    &:deep(.el-menu-item.is-active),
    &:deep(.el-sub-menu.is-active > .el-sub-menu__title) {
      color: #409eff;

      .el-icon {
        color: #409eff;
      }

      > span {
        color: #409eff;
      }
    }

    &:deep(.el-menu-item.is-active) {
      > span,
      > .el-icon {
        color: #409eff;
      }
    }
  }
}

@media (max-width: 768px) {
  .sidebar-menu {
    width: 64px;
    background-color: #121213;
    border-right: 1px solid #121213;
    color: #ffffff;
    &.collapsed {
      width: 0;
      overflow: hidden;
    }

    .sidebar-header {
      display: none;
    }
  }
}
</style>
