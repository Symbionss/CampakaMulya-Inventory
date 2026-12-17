<script setup>
import { computed, onMounted, ref } from 'vue'
import { Printer, Download } from 'lucide-vue-next'
import api from '@/services/api'
import { useToastStore } from '@/stores/toast'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseInput from '@/components/ui/BaseInput.vue'
import { borrowTypeLabel, borrowingStatusMeta, formatCurrency, formatDate, formatDateTime } from '@/utils/format'

const toast = useToastStore()

const reportType = ref('items')
const dateFrom = ref('')
const dateTo = ref('')
const loading = ref(true)

const items = ref([])
const transactions = ref([])
const borrowings = ref([])

async function loadReports() {
  loading.value = true
  try {
    const [iRes, tRes, bRes] = await Promise.all([
      api.get('/items', { params: { limit: 200 } }),
      api.get('/transactions', {
        params: {
          date_from: dateFrom.value || undefined,
          date_to: dateTo.value || undefined,
          limit: 200,
        },
      }),
      api.get('/borrowings', { params: { include_hidden: 'true', limit: 200 } }),
    ])
    items.value = iRes.data.data || []
    transactions.value = tRes.data.data || []
    borrowings.value = bRes.data.data || []
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal memuat data laporan.')
  } finally {
    loading.value = false
  }
}

onMounted(loadReports)

const filteredBorrowings = computed(() => {
  return borrowings.value.filter((b) => {
    const day = (b.submitted_at || '').slice(0, 10)
    if (dateFrom.value && day < dateFrom.value) return false
    if (dateTo.value && day > dateTo.value) return false
    return true
  })
})

function printPDF() {
  window.print()
}

function exportCSV() {
  let headers = []
  let rows = []

  if (reportType.value === 'items') {
    headers = ['Kode', 'Nama Barang', 'Kategori', 'Stok', 'Stok Min', 'Kondisi', 'Lokasi', 'Tarif Sewa']
    rows = items.value.map((i) => [i.code, i.name, i.category, i.stock, i.min_stock, i.condition, i.location, i.price])
  } else if (reportType.value === 'transactions') {
    headers = ['Tanggal', 'Tipe', 'Barang', 'Jumlah', 'Total Nilai', 'Petugas', 'Catatan']
    rows = transactions.value.map((t) => [formatDateTime(t.date), t.type === 'in' ? 'Masuk' : 'Keluar', t.item_name, t.quantity, t.total_price, t.user_name, t.notes])
  } else {
    headers = ['ID', 'Layanan', 'Barang', 'Jumlah', 'Pemohon', 'No HP', 'Status', 'Total Sewa']
    rows = filteredBorrowings.value.map((b) => [b.id, borrowTypeLabel(b.borrow_type), b.item_name, b.quantity, b.borrower_name, b.borrower_phone, borrowingStatusMeta(b.status).label, b.rental_total_price])
  }

  const csvLines = [headers, ...rows]
    .map((line) => line.map((cell) => `"${String(cell ?? '').replaceAll('"', '""')}"`).join(','))
    .join('\n')

  const blob = new Blob([csvLines], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `laporan-${reportType.value}-cimarangas.csv`
  link.click()
  URL.revokeObjectURL(url)
}
</script>

<template>
  <div class="space-y-5">
    <!-- Filter Bar (Disembunyikan saat cetak) -->
    <div class="print:hidden flex flex-col gap-4 rounded-2xl border border-slate-200 bg-white p-4 shadow-sm lg:flex-row lg:items-end lg:justify-between">
      <div class="grid flex-1 grid-cols-1 gap-3 sm:grid-cols-3">
        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Jenis Laporan</label>
          <select
            v-model="reportType"
            class="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900"
          >
            <option value="items">Rekap Stok Barang</option>
            <option value="transactions">Riwayat Barang Masuk/Keluar</option>
            <option value="borrowings">Rekap Peminjaman &amp; Sewa</option>
          </select>
        </div>

        <BaseInput v-model="dateFrom" type="date" label="Dari Tanggal" :disabled="reportType === 'items'" />
        <BaseInput v-model="dateTo" type="date" label="Sampai Tanggal" :disabled="reportType === 'items'" />
      </div>

      <div class="flex flex-wrap gap-2">
        <BaseButton variant="outline" @click="loadReports">Terapkan Filter</BaseButton>
        <BaseButton variant="outline" @click="exportCSV">
          <Download class="h-4 w-4" />
          <span>Export CSV</span>
        </BaseButton>
        <BaseButton @click="printPDF">
          <Printer class="h-4 w-4" />
          <span>Cetak / PDF</span>
        </BaseButton>
      </div>
    </div>

    <!-- Area Cetak -->
    <div class="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm print:border-0 print:p-0 print:shadow-none">
      <div class="border-b border-slate-200 pb-4 text-center">
        <p class="text-xs font-semibold uppercase tracking-wider text-slate-500">Pemerintah Desa Cimarangas</p>
        <h2 class="mt-1 text-lg font-bold text-slate-900">
          {{
            reportType === 'items'
              ? 'Laporan Rekapitulasi Stok Inventaris Desa'
              : reportType === 'transactions'
                ? 'Laporan Riwayat Barang Masuk & Keluar'
                : 'Laporan Peminjaman & Penyewaan Barang Warga'
          }}
        </h2>
        <p class="mt-0.5 text-xs text-slate-500">Dicetak pada {{ formatDate(new Date().toISOString().slice(0, 10)) }}</p>
      </div>

      <div v-if="loading" class="mt-6 h-40 animate-pulse rounded-xl bg-slate-100" />

      <!-- Tabel Rekap Barang -->
      <div v-else-if="reportType === 'items'" class="mt-4 overflow-x-auto">
        <table class="min-w-full divide-y divide-slate-200 text-sm">
          <thead>
            <tr class="text-left text-xs font-semibold uppercase text-slate-500">
              <th class="py-2 pr-3">Kode</th>
              <th class="py-2 pr-3">Nama Barang</th>
              <th class="py-2 pr-3">Kategori</th>
              <th class="py-2 pr-3">Stok</th>
              <th class="py-2 pr-3">Kondisi</th>
              <th class="py-2 pr-3">Lokasi</th>
              <th class="py-2 text-right">Tarif Sewa</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="i in items" :key="i.id">
              <td class="py-2.5 pr-3 font-mono text-xs">{{ i.code }}</td>
              <td class="py-2.5 pr-3 font-medium">{{ i.name }}</td>
              <td class="py-2.5 pr-3">{{ i.category }}</td>
              <td class="py-2.5 pr-3">{{ i.stock }} unit</td>
              <td class="py-2.5 pr-3">{{ i.condition }}</td>
              <td class="py-2.5 pr-3">{{ i.location || '-' }}</td>
              <td class="py-2.5 text-right">{{ formatCurrency(i.price) }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Tabel Transaksi -->
      <div v-else-if="reportType === 'transactions'" class="mt-4 overflow-x-auto">
        <table class="min-w-full divide-y divide-slate-200 text-sm">
          <thead>
            <tr class="text-left text-xs font-semibold uppercase text-slate-500">
              <th class="py-2 pr-3">Tanggal</th>
              <th class="py-2 pr-3">Jenis</th>
              <th class="py-2 pr-3">Barang</th>
              <th class="py-2 pr-3">Jumlah</th>
              <th class="py-2 pr-3">Petugas</th>
              <th class="py-2 pr-3">Catatan</th>
              <th class="py-2 text-right">Nilai</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="t in transactions" :key="t.id">
              <td class="py-2.5 pr-3 text-xs">{{ formatDateTime(t.date) }}</td>
              <td class="py-2.5 pr-3 font-medium">{{ t.type === 'in' ? 'Masuk' : 'Keluar' }}</td>
              <td class="py-2.5 pr-3">{{ t.item_name }}</td>
              <td class="py-2.5 pr-3">{{ t.quantity }} unit</td>
              <td class="py-2.5 pr-3 text-xs">{{ t.user_name || '-' }}</td>
              <td class="py-2.5 pr-3 text-xs">{{ t.notes || '-' }}</td>
              <td class="py-2.5 text-right">{{ formatCurrency(t.total_price) }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Tabel Peminjaman -->
      <div v-else class="mt-4 overflow-x-auto">
        <table class="min-w-full divide-y divide-slate-200 text-sm">
          <thead>
            <tr class="text-left text-xs font-semibold uppercase text-slate-500">
              <th class="py-2 pr-3">ID</th>
              <th class="py-2 pr-3">Layanan</th>
              <th class="py-2 pr-3">Barang</th>
              <th class="py-2 pr-3">Pemohon</th>
              <th class="py-2 pr-3">Jadwal</th>
              <th class="py-2 pr-3">Status</th>
              <th class="py-2 text-right">Total Sewa</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="b in filteredBorrowings" :key="b.id">
              <td class="py-2.5 pr-3">#{{ b.id }}</td>
              <td class="py-2.5 pr-3">{{ borrowTypeLabel(b.borrow_type) }}</td>
              <td class="py-2.5 pr-3 font-medium">{{ b.item_name }} ({{ b.quantity }})</td>
              <td class="py-2.5 pr-3">{{ b.borrower_name }}</td>
              <td class="py-2.5 pr-3 text-xs">{{ formatDate(b.borrow_date || b.requested_borrow_date) }}</td>
              <td class="py-2.5 pr-3">{{ borrowingStatusMeta(b.status).label }}</td>
              <td class="py-2.5 text-right">{{ formatCurrency(b.rental_total_price) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
