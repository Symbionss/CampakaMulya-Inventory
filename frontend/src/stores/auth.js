import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import api from '@/services/api'
import { TOKEN_KEY, USER_KEY, clearStoredSession, isTokenExpired } from '@/services/session'

// Sesi disimpan di sessionStorage: otomatis hilang saat tab/browser ditutup,
// sehingga komputer bersama di kantor desa tidak langsung masuk panel admin.
function loadStoredUser() {
  try {
    const raw = sessionStorage.getItem(USER_KEY)
    return raw ? JSON.parse(raw) : null
  } catch {
    return null
  }
}

function loadStoredToken() {
  const stored = sessionStorage.getItem(TOKEN_KEY) || ''
  if (stored && isTokenExpired(stored)) {
    clearStoredSession()
    return ''
  }
  return stored
}

export const useAuthStore = defineStore('auth', () => {
  const token = ref(loadStoredToken())
  const user = ref(token.value ? loadStoredUser() : null)
  // Token baru dianggap sah setelah dicek ke server sekali per sesi halaman.
  const verified = ref(false)

  const isAuthenticated = computed(() => Boolean(token.value) && !isTokenExpired(token.value))

  function setSession(newToken, newUser) {
    token.value = newToken
    user.value = newUser
    verified.value = true
    sessionStorage.setItem(TOKEN_KEY, newToken)
    sessionStorage.setItem(USER_KEY, JSON.stringify(newUser))
  }

  function logout() {
    token.value = ''
    user.value = null
    verified.value = false
    clearStoredSession()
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
    sessionStorage.setItem(USER_KEY, JSON.stringify(data.data))
    return data.data
  }

  // Pastikan token masih diterima server (belum kedaluwarsa, akun masih ada).
  async function verifySession() {
    if (!isAuthenticated.value) {
      logout()
      return false
    }
    if (verified.value) return true
    try {
      await fetchMe()
      verified.value = true
      return true
    } catch {
      logout()
      return false
    }
  }

  return {
    token,
    user,
    isAuthenticated,
    setSession,
    logout,
    login,
    fetchMe,
    verifySession,
  }
})
