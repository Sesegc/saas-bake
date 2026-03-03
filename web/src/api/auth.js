import { http } from './http'

export const login = async (payload) => {
  const { data } = await http.post('/api/v1/auth/login', payload)
  return data
}
