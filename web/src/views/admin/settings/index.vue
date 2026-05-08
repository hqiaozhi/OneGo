<!-- eslint-disable vue/multi-word-component-names -->
<template>
  <div class="settings-content">
    <RouterView />
  </div>
</template>

<script setup lang="ts"></script>

<style scoped>
.settings-content {
  height: 100%;
  overflow-y: auto;
  padding: 20px;
  background-color: #f5f7fa;
}
</style>
