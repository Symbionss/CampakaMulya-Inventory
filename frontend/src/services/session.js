export const TOKEN_KEY = 'campakamulya_token'
export const USER_KEY = 'campakamulya_user'

// Batas waktu tidak aktif sebelum admin otomatis dikeluarkan.
export const IDLE_TIMEOUT_MS = 30 * 60 * 1000

export function getStoredToken() {
  return sessionStorage.getItem(TOKEN_KEY) || ''
}

export function clearStoredSession() {
  sessionStorage.removeItem(TOKEN_KEY)
  sessionStorage.removeItem(USER_KEY)
  // Bersihkan sisa sesi versi lama yang dulu disimpan permanen di localStorage.
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(USER_KEY)
}

// Baca waktu kedaluwarsa (exp) dari JWT tanpa memverifikasi tanda tangan;
// verifikasi sebenarnya tetap dilakukan server.
export function isTokenExpired(token) {
  try {
    const payload = JSON.parse(atob(token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')))
    if (!payload.exp) return false
    return payload.exp * 1000 <= Date.now()
  } catch {
    return true
  }
}

// Sesi lama (versi sebelumnya) tersimpan permanen di localStorage: hapus saat aplikasi dimuat.
localStorage.removeItem(TOKEN_KEY)
localStorage.removeItem(USER_KEY)
