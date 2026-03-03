<template>
  <el-card>
    <template #header>
      <div style="display:flex;justify-content:space-between;align-items:center;">
        <span>会员管理</span>
        <el-button type="primary" @click="show=true">新增会员</el-button>
      </div>
    </template>
    <el-table :data="items" stripe>
      <el-table-column prop="name" label="姓名" />
      <el-table-column prop="phone" label="手机号" />
      <el-table-column prop="balance" label="储值余额" />
    </el-table>
  </el-card>

  <el-dialog v-model="show" title="新增会员">
    <el-form label-width="70px">
      <el-form-item label="姓名"><el-input v-model="form.name" /></el-form-item>
      <el-form-item label="手机"><el-input v-model="form.phone" /></el-form-item>
      <el-form-item label="余额"><el-input-number v-model="form.balance" :min="0" /></el-form-item>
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
import { createMember, getMembers } from '../api/admin'
const items = ref([])
const show = ref(false)
const form = reactive({ name: '', phone: '', balance: 0 })
const load = async () => { items.value = await getMembers() }
const onCreate = async () => {
  await createMember(form)
  ElMessage.success('新增成功')
  show.value = false
  form.name = ''; form.phone = ''; form.balance = 0
  await load()
}
onMounted(load)
</script>
