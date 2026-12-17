import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import api from '@/services/api'

const TOKEN_KEY = 'campakamulya_token'
const USER_KEY = 'campakamulya_user'

function loadStoredUser() {
  try {
    const raw = localStorage.getItem(USER_KEY)
    return raw ? JSON.parse(raw) : null
  } catch {
    return null
  }
}

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem(TOKEN_KEY) || '')
  const user = ref(loadStoredUser())

  const isAuthenticated = computed(() => Boolean(token.value))

  function setSession(newToken, newUser) {
    token.value = newToken
    user.value = newUser
    localStorage.setItem(TOKEN_KEY, newToken)
    localStorage.setItem(USER_KEY, JSON.stringify(newUser))
  }

  function logout() {
    token.value = ''
    user.value = null
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(USER_KEY)
  }

  async function login(credentials) {
    const { data } = await api.post('/auth/login', credentials)
    setSession(data.data.token, data.data.user)
    return data.data.user
  }

  async function fetchMe() {
    if (!token.value) return null
    const { data } = await api.get('/auth/me')
    user.value = data.data
    localStorage.setItem(USER_KEY, JSON.stringify(data.data))
    return data.data
  }

  return {
    token,
    user,
    isAuthenticated,
    setSession,
    logout,
    login,
    fetchMe,
  }
})
