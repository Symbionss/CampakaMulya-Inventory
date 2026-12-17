export function formatCurrency(value) {
  const num = Number(value || 0)
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(num)
}

export function formatDate(value) {
  if (!value) return '-'
  const date = new Date(value.length === 10 ? `${value}T00:00:00` : value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  }).format(date)
}

export function formatDateTime(value) {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  }).format(date)
}

export function todayISO() {
  const now = new Date()
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

export function borrowingStatusMeta(status) {
  switch (status) {
    case 'pending':
      return { label: 'Menunggu Persetujuan Admin', variant: 'warning' }
    case 'approved':
    case 'borrowed':
      return { label: 'Sedang Dipinjam', variant: 'info' }
    case 'returned':
      return { label: 'Selesai Dikembalikan', variant: 'success' }
    case 'rejected':
      return { label: 'Ditolak', variant: 'danger' }
    case 'cancelled':
      return { label: 'Dibatalkan', variant: 'neutral' }
    default:
      return { label: status || '-', variant: 'neutral' }
  }
}

export function returnStatusMeta(status) {
  switch (status) {
    case 'pending':
      return { label: 'Menunggu Cek Admin', variant: 'warning' }
    case 'verified':
      return { label: 'Pengembalian Disetujui', variant: 'success' }
    case 'rejected':
      return { label: 'Pengembalian Ditolak', variant: 'danger' }
    default:
      return { label: 'Belum Diajukan', variant: 'neutral' }
  }
}

export function serviceModeLabel(mode) {
  switch (mode) {
    case 'borrow':
      return 'Pinjam Gratis'
    case 'rent':
      return 'Sewa Barang'
    case 'both':
      return 'Pinjam Gratis / Sewa'
    default:
      return mode || '-'
  }
}

export function borrowTypeLabel(type) {
  return type === 'penyewaan' ? 'Sewa Barang' : 'Pinjam Gratis'
}
