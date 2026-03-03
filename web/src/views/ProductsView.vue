<template>
  <el-card>
    <template #header>商品管理</template>
    <el-table :data="items" stripe>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="category" label="分类" />
      <el-table-column prop="price" label="售价" />
      <el-table-column prop="cost" label="成本" />
    </el-table>
  </el-card>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { getProducts } from '../api/admin'
const items = ref([])
onMounted(async () => { items.value = await getProducts() })
</script>
