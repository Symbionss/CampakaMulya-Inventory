import axios from 'axios'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api',
  timeout: 15000,
})

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('cimarangas_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (response) => response,
  (error) => {
    const status = error.response?.status
    if (status === 401) {
      localStorage.removeItem('cimarangas_token')
      localStorage.removeItem('cimarangas_user')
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
