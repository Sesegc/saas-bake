<template>
  <el-container class="layout">
    <el-aside width="220px" class="aside">
      <h3>烘焙SaaS后台</h3>
      <el-menu :default-active="$route.path" router>
        <el-menu-item index="/dashboard">经营看板</el-menu-item>
        <el-menu-item index="/cashier">收银管理</el-menu-item>
        <el-menu-item index="/products">商品管理</el-menu-item>
        <el-menu-item index="/members">会员管理</el-menu-item>
        <el-menu-item index="/stores">门店管理</el-menu-item>
        <el-menu-item index="/finance">财务管理</el-menu-item>
        <el-menu-item index="/inventory">库存预警</el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="header">
        <div>欢迎，{{ user?.username }}（{{ user?.role }}）</div>
        <el-button size="small" @click="logout">退出登录</el-button>
      </el-header>
      <el-main>
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { authStore } from '../stores/auth'

const router = useRouter()
const user = computed(() => authStore.user)

const logout = () => {
  authStore.logout()
  router.push('/login')
}
</script>

<style scoped>
.layout { min-height: 100vh; }
.aside { background:#fff7f0; padding:16px; border-right:1px solid #eee; }
.header { display:flex; justify-content:space-between; align-items:center; background:white; border-bottom:1px solid #eee; }
</style>
