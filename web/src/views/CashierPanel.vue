<template>
  <el-row :gutter="16">
    <el-col :span="8">
      <el-card shadow="hover">
        <template #header>快速收款（P0）</template>
        <el-form label-width="88px">
          <el-form-item label="门店ID">
            <el-input-number v-model="form.storeId" :min="1" />
          </el-form-item>
          <el-form-item label="场景">
            <el-select v-model="form.scene" style="width: 100%">
              <el-option label="堂食" value="dine_in" />
              <el-option label="外带" value="takeaway" />
              <el-option label="自提" value="pickup" />
              <el-option label="外卖" value="delivery" />
            </el-select>
          </el-form-item>
          <el-form-item label="支付方式">
            <el-select v-model="form.payMethod" style="width: 100%">
              <el-option label="微信" value="wechat" />
              <el-option label="支付宝" value="alipay" />
              <el-option label="现金" value="cash" />
              <el-option label="刷卡" value="card" />
              <el-option label="储值" value="balance" />
            </el-select>
          </el-form-item>
          <el-form-item label="原价">
            <el-input-number v-model="form.originAmt" :precision="2" :min="0" />
          </el-form-item>
          <el-form-item label="优惠">
            <el-input-number v-model="form.discount" :precision="2" :min="0" />
          </el-form-item>
          <el-button type="primary" @click="onCreate">创建订单</el-button>
          <el-button @click="loadOrders">刷新列表</el-button>
        </el-form>
      </el-card>
    </el-col>

    <el-col :span="16">
      <el-card shadow="hover">
        <template #header>
          <div class="table-header">
            <span>订单列表</span>
            <el-button size="small" @click="loadOrders">刷新</el-button>
          </div>
        </template>

        <el-table :data="orders" stripe>
          <el-table-column prop="orderNo" label="订单号" min-width="180" />
          <el-table-column prop="storeId" label="门店" width="80" />
          <el-table-column prop="payMethod" label="支付方式" width="100" />
          <el-table-column prop="paidAmt" label="实收" width="100" />
          <el-table-column prop="refunded" label="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="row.refunded ? 'danger' : 'success'">{{ row.refunded ? '已退款' : '已支付' }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="120">
            <template #default="{ row }">
              <el-button link type="danger" :disabled="row.refunded" @click="onRefund(row)">退款</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </el-col>
  </el-row>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { createOrder, listOrders, refundOrder } from '../api/cashier'

const form = reactive({
  storeId: 1,
  scene: 'dine_in',
  payMethod: 'wechat',
  originAmt: 30,
  discount: 0
})

const orders = ref([])

const loadOrders = async () => {
  orders.value = await listOrders()
}

const onCreate = async () => {
  await createOrder({ ...form })
  ElMessage.success('收款成功，订单已创建')
  await loadOrders()
}

const onRefund = async (row) => {
  const reason = await ElMessageBox.prompt('请输入退款原因', '退款确认', {
    confirmButtonText: '确认退款',
    cancelButtonText: '取消'
  }).then(({ value }) => value)

  await refundOrder(row.orderNo, reason)
  ElMessage.success('退款成功')
  await loadOrders()
}

onMounted(loadOrders)
</script>

<style scoped>
.table-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
</style>
