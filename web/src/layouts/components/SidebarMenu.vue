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
  Link,
  Files,
  Operation,
  UploadFilled,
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
  Link,
  Files,
  Operation,
  UploadFilled,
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
    index: "/admin/bookmarks",
    title: "书签管理",
    icon: "Link",
    route: "/admin/bookmarks",
  },
  {
    index: "/admin/categories",
    title: "分类管理",
    icon: "Files",
    route: "/admin/categories",
  },
  {
    index: "/admin/git",
    title: "Git 同步",
    icon: "UploadFilled",
    route: "/admin/git",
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
        index: "/admin/settings/preferences",
        title: "用户设置",
        route: "/admin/settings/preferences",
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
