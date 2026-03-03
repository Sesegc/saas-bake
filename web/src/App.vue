<template>
  <div class="layout">
    <header class="header">
      <h1>烘焙SaaS · 前后端分离管理台</h1>
      <el-tag type="success">Web:5173</el-tag>
      <el-tag type="info">API:8080</el-tag>
    </header>
    <CashierPanel />
  </div>
</template>

<script setup>
import CashierPanel from './views/CashierPanel.vue'
</script>

<style scoped>
.layout {
  min-height: 100vh;
  background: linear-gradient(135deg, #fff8f3 0%, #fff 55%, #f5f9ff 100%);
  padding: 24px;
}

.header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}

h1 {
  margin: 0;
  color: #623412;
  font-size: 24px;
}
</style>
