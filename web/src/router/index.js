import { createRouter, createWebHistory } from 'vue-router'
import { authStore } from '../stores/auth'
import LoginView from '../views/LoginView.vue'
import AdminLayout from '../layout/AdminLayout.vue'
import DashboardView from '../views/DashboardView.vue'
import CashierPanel from '../views/CashierPanel.vue'
import ProductsView from '../views/ProductsView.vue'
import MembersView from '../views/MembersView.vue'
import FinanceView from '../views/FinanceView.vue'
import InventoryView from '../views/InventoryView.vue'
import StoresView from '../views/StoresView.vue'

const routes = [
  { path: '/login', name: 'login', component: LoginView },
  {
    path: '/',
    component: AdminLayout,
    children: [
      { path: '', redirect: '/dashboard' },
      { path: '/dashboard', component: DashboardView },
      { path: '/cashier', component: CashierPanel },
      { path: '/products', component: ProductsView },
      { path: '/members', component: MembersView },
      { path: '/finance', component: FinanceView },
      { path: '/inventory', component: InventoryView },
      { path: '/stores', component: StoresView }
    ]
  }
]

const router = createRouter({ history: createWebHistory(), routes })
router.beforeEach((to) => {
  if (to.path !== '/login' && !authStore.token) return '/login'
  if (to.path === '/login' && authStore.token) return '/dashboard'
  return true
})

export default router
