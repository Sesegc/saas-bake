<template>
  <el-card>
    <template #header>库存预警</template>
    <el-table :data="items" stripe>
      <el-table-column prop="material" label="原料" />
      <el-table-column prop="stock" label="当前库存" />
      <el-table-column prop="threshold" label="阈值" />
      <el-table-column prop="type" label="预警类型" />
      <el-table-column label="补货">
        <template #default="{ row }">
          <el-button size="small" @click="onAdjust(row.material)">+10</el-button>
        </template>
      </el-table-column>
    </el-table>
  </el-card>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { adjustStock, getAlerts } from '../api/admin'
const items = ref([])
const load = async () => { items.value = await getAlerts() }
const onAdjust = async (material) => {
  await adjustStock({ material, delta: 10 })
  ElMessage.success('库存已调整')
  await load()
}
onMounted(load)
</script>
