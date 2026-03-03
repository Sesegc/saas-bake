<template>
  <el-card>
    <template #header>
      <div style="display:flex;justify-content:space-between;align-items:center;">
        <span>门店管理</span>
        <el-button type="primary" @click="show=true">新增门店</el-button>
      </div>
    </template>
    <el-table :data="items" stripe>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="name" label="门店名" />
      <el-table-column prop="city" label="城市" />
    </el-table>
  </el-card>

  <el-dialog v-model="show" title="新增门店">
    <el-form label-width="70px">
      <el-form-item label="门店"><el-input v-model="form.name" /></el-form-item>
      <el-form-item label="城市"><el-input v-model="form.city" /></el-form-item>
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
import { createStore, getStores } from '../api/admin'
const items = ref([])
const show = ref(false)
const form = reactive({ name: '', city: '' })
const load = async () => { items.value = await getStores() }
const onCreate = async () => {
  await createStore(form)
  ElMessage.success('门店新增成功')
  show.value = false
  form.name = ''; form.city = ''
  await load()
}
onMounted(load)
</script>
