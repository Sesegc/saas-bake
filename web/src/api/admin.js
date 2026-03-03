import { http } from './http'

export const getDashboard = async () => (await http.get('/api/v1/bi/dashboard')).data
export const getDailySummary = async () => (await http.get('/api/v1/finance/daily-summary')).data
export const getProducts = async () => (await http.get('/api/v1/products')).data.items || []
export const getMembers = async () => (await http.get('/api/v1/members')).data.items || []
export const getAlerts = async () => (await http.get('/api/v1/inventory/alerts')).data.items || []
