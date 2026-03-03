<template>
  <el-row :gutter="16">
    <el-col :span="10">
      <el-card>
        <template #header>财务概览</template>
        <el-descriptions :column="1" border>
          <el-descriptions-item label="总收款">¥{{ data.totalIncome }}</el-descriptions-item>
          <el-descriptions-item label="退款">¥{{ data.refundAmount }}</el-descriptions-item>
          <el-descriptions-item label="净营收">¥{{ data.netIncome }}</el-descriptions-item>
          <el-descriptions-item label="订单数">{{ data.orderCount }}</el-descriptions-item>
        </el-descriptions>
      </el-card>
    </el-col>
    <el-col :span="14">
      <el-card>
        <template #header>对账列表</template>
        <el-table :data="reconcile" stripe>
          <el-table-column prop="platform" label="平台" />
          <el-table-column prop="status" label="状态" />
          <el-table-column prop="amount" label="金额" />
        </el-table>
      </el-card>
    </el-col>
  </el-row>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { getDailySummary, getReconcile } from '../api/admin'
const data = ref({})
const reconcile = ref([])
onMounted(async () => {
  data.value = await getDailySummary()
  reconcile.value = await getReconcile()
})
</script>
