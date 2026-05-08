<template>
  <div class="main-layout">
    <div class="layout-wrapper">
      <aside class="layout-sidebar" :class="{ collapsed: isSidebarCollapsed }">
        <SidebarMenu :title="title" :collapsed="isSidebarCollapsed" />
      </aside>

      <div
        class="layout-content"
        :class="{ 'sidebar-collapsed': isSidebarCollapsed }"
      >
        <header class="layout-header">
          <HeaderNav
            :is-sidebar-collapsed="isSidebarCollapsed"
            @toggle-sidebar="toggleSidebar"
          />
        </header>
        <div class="layout-container">
          <main class="layout-main">
            <RouterView ref="routerViewRef" />
          </main>
        </div>
      </div>

      <footer v-if="showFooter" class="layout-footer">
        <div class="footer-content">
          <span>© 2026 OneGo. All rights reserved.</span>
        </div>
      </footer>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from "vue";
import HeaderNav from "./components/HeaderNav.vue";
import SidebarMenu from "./components/SidebarMenu.vue";
import { RouterView, useRoute } from "vue-router";

const title = ref("OneGo");
const isSidebarCollapsed = ref(false);
const routerViewRef = ref();

const route = useRoute();

const showFooter = computed(() => {
  return !route.meta?.hideFooter;
});

const toggleSidebar = () => {
  isSidebarCollapsed.value = !isSidebarCollapsed.value;
};
</script>

<style scoped>
.main-layout {
  height: 100vh;
  display: flex;
  background: #181818;
}

.layout-wrapper {
  display: flex;
  flex: 1;
  overflow: hidden;
  position: relative;
}

.layout-sidebar {
  background: #181818;
  transition: width 0.3s ease;
  position: fixed;
  top: 0;
  left: 0;
  z-index: 1001;
  display: flex;
  flex-direction: column;
  backdrop-filter: blur(10px);
}

.layout-sidebar.collapsed {
  width: 64px;
}

.layout-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  margin-left: 150px;
  height: 100vh;
  overflow: hidden;
  transition: margin-left 0.3s ease;
}

.layout-content.sidebar-collapsed {
  margin-left: 64px;
}

.layout-header {
  background-color: #181818;
  backdrop-filter: blur(10px);
  color: #ffffff;
}

.layout-container {
  flex: 1;
  overflow-y: auto;
  min-height: 0;
}

.layout-main {
  min-height: 100%;
  padding: 3px;
  overflow-x: hidden;
  overflow-y: auto;
  box-sizing: border-box;
  position: relative;
  backdrop-filter: blur(10px);
  display: flex;
  flex-direction: column;
  background-color: #f5f7fa;
}

.layout-main > :deep(*) {
  flex: 1;
  background-color: #f5f7fa;
}

.layout-footer {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  z-index: 999;
  background-color: #121213;
  color: #ffffff;
  height: 15px;
}

.footer-content {
  text-align: center;
}

.layout-sidebar,
.layout-content {
  height: 100vh;
}

.layout-sidebar :deep(.sidebar-menu) {
  flex: 1;
  display: flex;
  flex-direction: column;
}

@media (max-width: 768px) {
  .layout-sidebar {
    height: 100vh;
  }

  .layout-sidebar.collapsed {
    width: 0;
    overflow: hidden;
  }

  .layout-content {
    margin-left: 64px;
    height: 100vh;
  }

  .layout-content.sidebar-collapsed {
    margin-left: 0;
  }

  .layout-main {
    padding: 12px;
    min-height: calc(100vh - 60px);
    overflow-x: hidden;
  }
}
</style>
