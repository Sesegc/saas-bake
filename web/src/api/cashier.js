import { http } from './http'

export const listOrders = async () => {
  const { data } = await http.get('/api/v1/cashier/orders')
  return data.items ?? []
}

export const createOrder = async (payload) => {
  const { data } = await http.post('/api/v1/cashier/orders', payload)
  return data
}

export const refundOrder = async (orderNo, reason) => {
  const { data } = await http.post(`/api/v1/cashier/orders/${orderNo}/refund`, { reason })
  return data
}
