<template>
  <el-row :gutter="16">
    <el-col :span="6"><el-card>今日营收：¥{{ data.todayIncome }}</el-card></el-col>
    <el-col :span="6"><el-card>昨日营收：¥{{ data.yesterdayIncome }}</el-card></el-col>
    <el-col :span="6"><el-card>热销第一：{{ data.topProducts?.[0]?.name || '-' }}</el-card></el-col>
    <el-col :span="6"><el-card>门店第一：{{ data.incomeRank?.[0]?.store || '-' }}</el-card></el-col>
  </el-row>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { getDashboard } from '../api/admin'

const data = ref({})
onMounted(async () => { data.value = await getDashboard() })
</script>
