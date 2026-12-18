<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { Printer, Download, FileSpreadsheet } from 'lucide-vue-next'
import api from '@/services/api'
import { useToastStore } from '@/stores/toast'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseInput from '@/components/ui/BaseInput.vue'
import { downloadExcel } from '@/utils/exportExcel'
import { borrowTypeLabel, borrowingStatusMeta, formatCurrency, formatDate, formatDateTime } from '@/utils/format'

const toast = useToastStore()

const reportType = ref('items')
const dateFrom = ref('')
const dateTo = ref('')
const loading = ref(true)

// ===== Periode laporan: semua / per bulan / per tahun / rentang tanggal =====
const now = new Date()
const periodMode = ref('month')
const selectedMonth = ref(`${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`)
const selectedYear = ref(String(now.getFullYear()))
const yearOptions = Array.from({ length: 6 }, (_, i) => String(now.getFullYear() - i))

const MONTH_NAMES = [
  'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
  'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember',
]

// Input type="month" bawaan browser menampilkan nama bulan dalam bahasa browser
// (mis. "December"), jadi bulan & tahun dipilih lewat dua dropdown berbahasa Indonesia.
const pickedMonth = computed({
  get: () => selectedMonth.value.split('-')[1],
  set: (m) => { selectedMonth.value = `${selectedMonth.value.split('-')[0]}-${m}` },
})
const pickedMonthYear = computed({
  get: () => selectedMonth.value.split('-')[0],
  set: (y) => { selectedMonth.value = `${y}-${selectedMonth.value.split('-')[1]}` },
})

function applyPeriod() {
  if (periodMode.value === 'month' && selectedMonth.value) {
    const [y, m] = selectedMonth.value.split('-').map(Number)
    const lastDay = new Date(y, m, 0).getDate()
    dateFrom.value = `${selectedMonth.value}-01`
    dateTo.value = `${selectedMonth.value}-${String(lastDay).padStart(2, '0')}`
  } else if (periodMode.value === 'year' && selectedYear.value) {
    dateFrom.value = `${selectedYear.value}-01-01`
    dateTo.value = `${selectedYear.value}-12-31`
  } else if (periodMode.value === 'all') {
    dateFrom.value = ''
    dateTo.value = ''
  }
}

const periodLabel = computed(() => {
  if (reportType.value === 'items') return 'Posisi stok terkini'
  if (periodMode.value === 'month' && selectedMonth.value) {
    const [y, m] = selectedMonth.value.split('-').map(Number)
    return `Bulan ${MONTH_NAMES[m - 1]} ${y}`
  }
  if (periodMode.value === 'year') return `Tahun ${selectedYear.value}`
  if (periodMode.value === 'custom' && (dateFrom.value || dateTo.value)) {
    return `${dateFrom.value ? formatDate(dateFrom.value) : 'Awal'} s.d. ${dateTo.value ? formatDate(dateTo.value) : 'sekarang'}`
  }
  return 'Semua periode'
})

const periodSlug = computed(() => {
  if (reportType.value === 'items') return new Date().toISOString().slice(0, 10)
  if (periodMode.value === 'month') return selectedMonth.value
  if (periodMode.value === 'year') return selectedYear.value
  if (periodMode.value === 'custom') return `${dateFrom.value || 'awal'}_${dateTo.value || 'sekarang'}`
  return 'semua'
})

// Server membatasi 200 baris per permintaan, jadi ambil semua halaman.
async function fetchAll(url, params) {
  const all = []
  for (let page = 1; page <= 50; page++) {
    const res = await api.get(url, { params: { ...params, page, limit: 200 } })
    const rows = res.data.data || []
    all.push(...rows)
    if (rows.length < 200) break
  }
  return all
}

const items = ref([])
const transactions = ref([])
const borrowings = ref([])

async function loadReports() {
  loading.value = true
  try {
    const [allItems, allTransactions, allBorrowings] = await Promise.all([
      fetchAll('/items', {}),
      fetchAll('/transactions', {
        date_from: dateFrom.value || undefined,
        date_to: dateTo.value || undefined,
      }),
      fetchAll('/borrowings', { include_hidden: 'true' }),
    ])
    items.value = allItems
    transactions.value = allTransactions
    borrowings.value = allBorrowings
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal memuat data laporan.')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  applyPeriod()
  loadReports()
})

watch([periodMode, selectedMonth, selectedYear], () => {
  if (periodMode.value === 'custom') return
  applyPeriod()
  loadReports()
})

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

const reportTitle = computed(() =>
  reportType.value === 'items'
    ? 'Laporan Rekapitulasi Stok Inventaris Desa'
    : reportType.value === 'transactions'
      ? 'Laporan Riwayat Barang Masuk & Keluar'
      : 'Laporan Peminjaman & Penyewaan Barang Warga',
)

// Satu sumber data untuk CSV dan Excel agar isinya selalu sama.
const reportTable = computed(() => {
  if (reportType.value === 'items') {
    return {
      columns: [
        { header: 'Kode' },
        { header: 'Nama Barang' },
        { header: 'Kategori' },
        { header: 'Stok', type: 'number' },
        { header: 'Stok Min', type: 'number' },
        { header: 'Kondisi' },
        { header: 'Lokasi' },
        { header: 'Tarif Sewa / Hari', type: 'currency' },
      ],
      rows: items.value.map((i) => [i.code, i.name, i.category, i.stock, i.min_stock, i.condition, i.location || '-', i.price]),
    }
  }
  if (reportType.value === 'transactions') {
    return {
      columns: [
        { header: 'Tanggal' },
        { header: 'Jenis' },
        { header: 'Barang' },
        { header: 'Jumlah', type: 'number' },
        { header: 'Total Nilai', type: 'currency' },
        { header: 'Petugas' },
        { header: 'Catatan' },
      ],
      rows: transactions.value.map((t) => [
        formatDateTime(t.date),
        t.type === 'in' ? 'Masuk' : 'Keluar',
        t.item_name,
        t.quantity,
        t.total_price,
        t.user_name || '-',
        t.notes || '-',
      ]),
    }
  }
  return {
    columns: [
      { header: 'ID', type: 'number' },
      { header: 'Layanan' },
      { header: 'Barang' },
      { header: 'Jumlah', type: 'number' },
      { header: 'Pemohon' },
      { header: 'No HP' },
      { header: 'Tanggal Pinjam' },
      { header: 'Status' },
      { header: 'Total Sewa', type: 'currency' },
    ],
    rows: filteredBorrowings.value.map((b) => [
      b.id,
      borrowTypeLabel(b.borrow_type),
      b.item_name,
      b.quantity,
      b.borrower_name,
      b.borrower_phone,
      formatDate(b.borrow_date || b.requested_borrow_date),
      borrowingStatusMeta(b.status).label,
      b.rental_total_price,
    ]),
  }
})

function fileBaseName() {
  const jenis = { items: 'stok-barang', transactions: 'barang-masuk-keluar', borrowings: 'peminjaman-sewa' }[reportType.value]
  return `laporan-${jenis}-campakamulya-${periodSlug.value}`
}

function exportCSV() {
  const { columns, rows } = reportTable.value
  const csvLines = [columns.map((c) => c.header), ...rows]
    .map((line) => line.map((cell) => `"${String(cell ?? '').replaceAll('"', '""')}"`).join(','))
    .join('\n')

  const blob = new Blob(['\ufeff' + csvLines], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `${fileBaseName()}.csv`
  link.click()
  URL.revokeObjectURL(url)
}

const exportingExcel = ref(false)

async function exportExcel() {
  exportingExcel.value = true
  try {
    await downloadExcel({
      fileName: `${fileBaseName()}.xlsx`,
      sheetName: 'Laporan',
      title: `${reportTitle.value} — Desa Campaka Mulya`,
      subtitle: `${periodLabel.value} · Dicetak pada ${formatDateTime(new Date().toISOString())} · ${reportTable.value.rows.length} baris data`,
      columns: reportTable.value.columns,
      rows: reportTable.value.rows,
    })
    toast.success('File Excel berhasil diunduh.')
  } catch (err) {
    toast.error('Gagal membuat file Excel.')
  } finally {
    exportingExcel.value = false
  }
}
</script>

<template>
  <div class="space-y-5">
    <!-- Filter Bar (Disembunyikan saat cetak) -->
    <div class="print:hidden flex flex-col gap-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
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

        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Periode</label>
          <select
            v-model="periodMode"
            :disabled="reportType === 'items'"
            class="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 disabled:bg-slate-100 disabled:text-slate-400"
          >
            <option value="month">Per Bulan</option>
            <option value="year">Per Tahun</option>
            <option value="all">Semua Periode</option>
            <option value="custom">Rentang Tanggal</option>
          </select>
        </div>

        <template v-if="periodMode === 'month'">
          <div class="lg:col-span-2">
            <label class="mb-1.5 block text-sm font-medium text-slate-700">Bulan</label>
            <div class="grid grid-cols-[1fr_auto] gap-2">
              <select
                v-model="pickedMonth"
                aria-label="Bulan"
                :disabled="reportType === 'items'"
                class="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 disabled:bg-slate-100 disabled:text-slate-400"
              >
                <option v-for="(name, i) in MONTH_NAMES" :key="name" :value="String(i + 1).padStart(2, '0')">
                  {{ name }}
                </option>
              </select>
              <select
                v-model="pickedMonthYear"
                aria-label="Tahun"
                :disabled="reportType === 'items'"
                class="rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 disabled:bg-slate-100 disabled:text-slate-400"
              >
                <option v-for="y in yearOptions" :key="y" :value="y">{{ y }}</option>
              </select>
            </div>
          </div>
        </template>
        <template v-else-if="periodMode === 'year'">
          <div class="lg:col-span-2">
            <label class="mb-1.5 block text-sm font-medium text-slate-700">Tahun</label>
            <select
              v-model="selectedYear"
              :disabled="reportType === 'items'"
              class="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 disabled:bg-slate-100 disabled:text-slate-400"
            >
              <option v-for="y in yearOptions" :key="y" :value="y">{{ y }}</option>
            </select>
          </div>
        </template>
        <template v-else-if="periodMode === 'custom'">
          <BaseInput v-model="dateFrom" type="date" label="Dari Tanggal" :disabled="reportType === 'items'" />
          <BaseInput v-model="dateTo" type="date" label="Sampai Tanggal" :disabled="reportType === 'items'" />
        </template>
      </div>

      <p v-if="reportType === 'items'" class="-mt-1 text-xs text-slate-500">
        Rekap stok selalu menampilkan posisi stok saat ini. Pilih laporan lain untuk memfilter per bulan atau per tahun.
      </p>

      <div class="flex flex-wrap items-center justify-end gap-2 border-t border-slate-100 pt-4">
        <p class="mr-auto text-sm font-semibold text-emerald-800">{{ periodLabel }}</p>
        <BaseButton v-if="periodMode === 'custom'" variant="ghost" @click="loadReports">Terapkan</BaseButton>
        <BaseButton :loading="exportingExcel" @click="exportExcel">
          <FileSpreadsheet v-if="!exportingExcel" class="h-4 w-4" />
          <span>Unduh Excel</span>
        </BaseButton>
        <BaseButton variant="outline" @click="exportCSV">
          <Download class="h-4 w-4" />
          <span>CSV</span>
        </BaseButton>
        <BaseButton variant="outline" @click="printPDF">
          <Printer class="h-4 w-4" />
          <span>Cetak / PDF</span>
        </BaseButton>
      </div>
    </div>

    <!-- Area Cetak -->
    <div class="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm print:border-0 print:p-0 print:shadow-none">
      <div class="border-b border-slate-200 pb-4 text-center">
        <p class="text-xs font-semibold uppercase tracking-wider text-slate-500">Pemerintah Desa Campaka Mulya</p>
        <h2 class="mt-1 text-lg font-bold text-slate-900">
          {{ reportTitle }}
        </h2>
        <p class="mt-0.5 text-sm font-medium text-slate-700">{{ periodLabel }}</p>
        <p class="mt-0.5 text-xs text-slate-500">Dicetak pada {{ formatDate(new Date().toISOString().slice(0, 10)) }}</p>
      </div>

      <div v-if="loading" class="mt-6 h-40 animate-pulse rounded-xl bg-slate-100" />

      <!-- Tabel Rekap Barang -->
      <div v-else-if="reportType === 'items'" class="mt-4 overflow-x-auto">
        <table class="w-full min-w-[720px] divide-y divide-slate-200 text-sm print:min-w-0">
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
            <tr v-if="items.length === 0">
              <td colspan="7" class="py-10 text-center text-sm text-slate-500">Belum ada data barang.</td>
            </tr>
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
        <table class="w-full min-w-[720px] divide-y divide-slate-200 text-sm print:min-w-0">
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
            <tr v-if="transactions.length === 0">
              <td colspan="7" class="py-10 text-center text-sm text-slate-500">Tidak ada transaksi pada periode ini.</td>
            </tr>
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
        <table class="w-full min-w-[720px] divide-y divide-slate-200 text-sm print:min-w-0">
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
            <tr v-if="filteredBorrowings.length === 0">
              <td colspan="7" class="py-10 text-center text-sm text-slate-500">Tidak ada peminjaman pada periode ini.</td>
            </tr>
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
