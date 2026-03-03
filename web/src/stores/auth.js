const TOKEN_KEY = 'saas_bake_token'
const USER_KEY = 'saas_bake_user'

export const authStore = {
  get token() {
    return localStorage.getItem(TOKEN_KEY) || ''
  },
  get user() {
    const raw = localStorage.getItem(USER_KEY)
    return raw ? JSON.parse(raw) : null
  },
  setSession(token, user) {
    localStorage.setItem(TOKEN_KEY, token)
    localStorage.setItem(USER_KEY, JSON.stringify(user))
  },
  logout() {
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(USER_KEY)
  }
}
