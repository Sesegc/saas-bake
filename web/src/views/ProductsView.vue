<template>
  <el-card>
    <template #header>
      <div style="display:flex;justify-content:space-between;align-items:center;">
        <span>商品管理</span>
        <el-button type="primary" @click="show = true">新增商品</el-button>
      </div>
    </template>
    <el-table :data="items" stripe>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="category" label="分类" />
      <el-table-column prop="price" label="售价" />
      <el-table-column prop="cost" label="成本" />
    </el-table>
  </el-card>

  <el-dialog v-model="show" title="新增商品">
    <el-form label-width="70px">
      <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
      <el-form-item label="分类"><el-input v-model="form.category" /></el-form-item>
      <el-form-item label="售价"><el-input-number v-model="form.price" :min="0" /></el-form-item>
      <el-form-item label="成本"><el-input-number v-model="form.cost" :min="0" /></el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="show=false">取消</el-button>
      <el-button type="primary" @click="onCreate">保存</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { createProduct, getProducts } from '../api/admin'

const items = ref([])
const show = ref(false)
const form = reactive({ name: '', category: '', price: 0, cost: 0 })
const load = async () => { items.value = await getProducts() }
const onCreate = async () => {
  await createProduct(form)
  ElMessage.success('新增成功')
  show.value = false
  form.name = ''; form.category = ''; form.price = 0; form.cost = 0
  await load()
}
onMounted(load)
</script>
