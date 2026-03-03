<template>
  <el-card>
    <template #header>会员管理</template>
    <el-table :data="items" stripe>
      <el-table-column prop="name" label="姓名" />
      <el-table-column prop="phone" label="手机号" />
      <el-table-column prop="balance" label="储值余额" />
    </el-table>
  </el-card>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { getMembers } from '../api/admin'
const items = ref([])
onMounted(async () => { items.value = await getMembers() })
</script>
