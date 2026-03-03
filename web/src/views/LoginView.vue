<template>
  <div class="login-wrap">
    <el-card class="card" shadow="hover">
      <h2>烘焙SaaS 后台登录</h2>
      <el-form label-width="70px">
        <el-form-item label="账号"><el-input v-model="form.username" /></el-form-item>
        <el-form-item label="密码"><el-input v-model="form.password" type="password" show-password /></el-form-item>
      </el-form>
      <el-button type="primary" @click="onLogin" :loading="loading" style="width:100%">登录</el-button>
      <p class="tip">测试账号：owner / manager / cashier，密码均为 123456</p>
    </el-card>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { login } from '../api/auth'
import { authStore } from '../stores/auth'

const router = useRouter()
const loading = ref(false)
const form = reactive({ username: 'owner', password: '123456' })

const onLogin = async () => {
  loading.value = true
  try {
    const { token, user } = await login(form)
    authStore.setSession(token, user)
    ElMessage.success('登录成功')
    router.push('/dashboard')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-wrap{min-height:100vh;display:flex;justify-content:center;align-items:center;background:linear-gradient(120deg,#fff8f3,#f4f8ff)}
.card{width:420px}
.tip{color:#888;font-size:12px;margin-top:10px}
</style>
