<template>
  <el-card>
    <template #header>库存预警</template>
    <el-table :data="items" stripe>
      <el-table-column prop="material" label="原料" />
      <el-table-column prop="stock" label="当前库存" />
      <el-table-column prop="threshold" label="阈值" />
      <el-table-column prop="type" label="预警类型" />
    </el-table>
  </el-card>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { getAlerts } from '../api/admin'
const items = ref([])
onMounted(async () => { items.value = await getAlerts() })
</script>
