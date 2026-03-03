import { http } from './http'

export const getDashboard = async () => (await http.get('/api/v1/bi/dashboard')).data
export const getDailySummary = async () => (await http.get('/api/v1/finance/daily-summary')).data
export const getReconcile = async () => (await http.get('/api/v1/finance/reconcile')).data.items || []

export const getProducts = async () => (await http.get('/api/v1/products')).data.items || []
export const createProduct = async (payload) => (await http.post('/api/v1/products', payload)).data

export const getMembers = async () => (await http.get('/api/v1/members')).data.items || []
export const createMember = async (payload) => (await http.post('/api/v1/members', payload)).data

export const getAlerts = async () => (await http.get('/api/v1/inventory/alerts')).data.items || []
export const adjustStock = async (payload) => (await http.post('/api/v1/inventory/adjust', payload)).data

export const getStores = async () => (await http.get('/api/v1/stores')).data.items || []
export const createStore = async (payload) => (await http.post('/api/v1/stores', payload)).data
