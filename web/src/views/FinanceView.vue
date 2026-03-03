<template>
  <el-card>
    <template #header>财务概览</template>
    <el-descriptions :column="2" border>
      <el-descriptions-item label="总收款">¥{{ data.totalIncome }}</el-descriptions-item>
      <el-descriptions-item label="退款">¥{{ data.refundAmount }}</el-descriptions-item>
      <el-descriptions-item label="净营收">¥{{ data.netIncome }}</el-descriptions-item>
      <el-descriptions-item label="订单数">{{ data.orderCount }}</el-descriptions-item>
    </el-descriptions>
  </el-card>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { getDailySummary } from '../api/admin'
const data = ref({})
onMounted(async () => { data.value = await getDailySummary() })
</script>
