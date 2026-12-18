import axios from 'axios'
import { clearStoredSession, getStoredToken } from '@/services/session'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api',
  timeout: 15000,
})

api.interceptors.request.use((config) => {
  const token = getStoredToken()
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (response) => response,
  (error) => {
    const status = error.response?.status
    const isLoginRequest = error.config?.url?.includes('/auth/login')
    if (status === 401 && !isLoginRequest) {
      clearStoredSession()
      // Sesi ditolak server: kembali ke halaman login (muat ulang agar state ikut bersih).
      if (window.location.pathname.startsWith('/admin')) {
        const redirect = encodeURIComponent(window.location.pathname + window.location.search)
        window.location.assign(`/login?redirect=${redirect}&expired=1`)
      }
    }

    const friendlyMessage =
      error.response?.data?.message ||
      (error.code === 'ECONNABORTED'
        ? 'Koneksi ke server melebihi batas waktu. Silakan coba lagi.'
        : 'Tidak dapat terhubung ke server. Pastikan server backend berjalan.')

    error.friendlyMessage = friendlyMessage
    return Promise.reject(error)
  }
)

export default api
