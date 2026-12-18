<script setup>
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import {
  Package,
  Boxes,
  Clock,
  ClipboardCheck,
  RotateCcw,
  Wallet,
  AlertTriangle,
  ArrowRight,
  CheckCircle2,
} from 'lucide-vue-next'
import api from '@/services/api'
import { useToastStore } from '@/stores/toast'
import StatusBadge from '@/components/ui/StatusBadge.vue'
import { formatCurrency } from '@/utils/format'

const toast = useToastStore()
const loading = ref(true)
const summary = ref({
  total_items: 0,
  total_stock_units: 0,
  low_stock_count: 0,
  pending_borrowings: 0,
  active_borrowings: 0,
  pending_returns: 0,
  verified_rental_total: 0,
  low_stock_items: [],
})

onMounted(async () => {
  loading.value = true
  try {
    const { data } = await api.get('/dashboard/summary')
    summary.value = data.data
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal memuat ringkasan dashboard.')
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="space-y-6">
    <!-- Metrik Utama -->
    <div class="grid grid-cols-2 gap-3 sm:gap-4 xl:grid-cols-3">
      <div class="rounded-2xl border border-slate-200 bg-white p-4 shadow-sm sm:p-5">
        <div class="flex items-start justify-between gap-2">
          <span class="text-xs font-medium leading-snug text-slate-500 sm:text-sm">Total Jenis Barang</span>
          <Package class="h-5 w-5 shrink-0 text-emerald-600" />
        </div>
        <p class="mt-2 text-lg font-bold text-slate-900 sm:text-2xl">{{ summary.total_items }}</p>
      </div>

      <div class="rounded-2xl border border-slate-200 bg-white p-4 shadow-sm sm:p-5">
        <div class="flex items-start justify-between gap-2">
          <span class="text-xs font-medium leading-snug text-slate-500 sm:text-sm">Total Unit Tersedia</span>
          <Boxes class="h-5 w-5 shrink-0 text-sky-600" />
        </div>
        <p class="mt-2 text-lg font-bold text-slate-900 sm:text-2xl">{{ summary.total_stock_units }} unit</p>
      </div>

      <div class="rounded-2xl border border-slate-200 bg-white p-4 shadow-sm sm:p-5">
        <div class="flex items-start justify-between gap-2">
          <span class="text-xs font-medium leading-snug text-slate-500 sm:text-sm">Menunggu Persetujuan</span>
          <Clock class="h-5 w-5 shrink-0" :class="summary.pending_borrowings > 0 ? 'text-amber-500' : 'text-slate-400'" />
        </div>
        <!-- Warna peringatan hanya saat memang ada pengajuan yang perlu diproses. -->
        <p
          class="mt-2 text-lg font-bold sm:text-2xl"
          :class="summary.pending_borrowings > 0 ? 'text-amber-700' : 'text-slate-900'"
        >
          {{ summary.pending_borrowings }} pengajuan
        </p>
      </div>

      <div class="rounded-2xl border border-slate-200 bg-white p-4 shadow-sm sm:p-5">
        <div class="flex items-start justify-between gap-2">
          <span class="text-xs font-medium leading-snug text-slate-500 sm:text-sm">Sedang Dipinjam / Disewa</span>
          <ClipboardCheck class="h-5 w-5 shrink-0 text-sky-600" />
        </div>
        <p class="mt-2 text-lg font-bold text-slate-900 sm:text-2xl">{{ summary.active_borrowings }} transaksi</p>
      </div>

      <div class="rounded-2xl border border-slate-200 bg-white p-4 shadow-sm sm:p-5">
        <div class="flex items-start justify-between gap-2">
          <span class="text-xs font-medium leading-snug text-slate-500 sm:text-sm">Pengembalian Menunggu Cek</span>
          <RotateCcw class="h-5 w-5 shrink-0" :class="summary.pending_returns > 0 ? 'text-amber-600' : 'text-slate-400'" />
        </div>
        <p class="mt-2 text-lg font-bold text-slate-900 sm:text-2xl">{{ summary.pending_returns }} pengajuan</p>
      </div>

      <div class="rounded-2xl border border-slate-200 bg-white p-4 shadow-sm sm:p-5">
        <div class="flex items-start justify-between gap-2">
          <span class="text-xs font-medium leading-snug text-slate-500 sm:text-sm">Total Pendapatan Sewa</span>
          <Wallet class="h-5 w-5 shrink-0 text-emerald-600" />
        </div>
        <p class="mt-2 text-lg font-bold text-emerald-700 sm:text-2xl">{{ formatCurrency(summary.verified_rental_total) }}</p>
      </div>
    </div>

    <!-- Pintasan & Peringatan Stok Menipis -->
    <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
      <div class="flex flex-col rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2">
            <AlertTriangle v-if="summary.low_stock_count > 0" class="h-5 w-5 shrink-0 text-red-500" />
            <CheckCircle2 v-else class="h-5 w-5 shrink-0 text-emerald-600" />
            <h2 class="text-base font-bold text-slate-900">Barang Stok Menipis</h2>
          </div>
          <StatusBadge :variant="summary.low_stock_count > 0 ? 'danger' : 'success'">
            {{ summary.low_stock_count }} barang
          </StatusBadge>
        </div>

        <div v-if="loading" class="mt-4 h-24 animate-pulse rounded-xl bg-slate-100" />
        <div
          v-else-if="summary.low_stock_items.length === 0"
          class="mt-4 flex flex-1 flex-col items-center justify-center gap-2 rounded-xl bg-emerald-50/60 px-4 py-8 text-center"
        >
          <CheckCircle2 class="h-8 w-8 text-emerald-600" />
          <p class="text-sm font-semibold text-slate-800">Stok aman</p>
          <p class="text-xs text-slate-500">Semua barang berada di atas batas minimum.</p>
        </div>
        <ul v-else class="mt-4 divide-y divide-slate-100">
          <li
            v-for="item in summary.low_stock_items"
            :key="item.id"
            class="flex items-center justify-between py-2.5 text-sm"
          >
            <div>
              <p class="font-semibold text-slate-900">{{ item.name }}</p>
              <p class="text-xs text-slate-500">Kode: {{ item.code }} • Batas min: {{ item.min_stock }}</p>
            </div>
            <StatusBadge variant="danger">Sisa {{ item.stock }}</StatusBadge>
          </li>
        </ul>
      </div>

      <div class="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
        <h2 class="text-base font-bold text-slate-900">Aksi Cepat Petugas</h2>

        <div class="mt-4 space-y-2.5">
          <RouterLink
            to="/admin/borrowings"
            class="flex items-center justify-between rounded-xl border border-slate-200 p-3.5 text-sm font-semibold text-slate-800 hover:bg-slate-50"
          >
            <span>Proses Pengajuan Pinjam &amp; Pengembalian</span>
            <ArrowRight class="h-4 w-4 text-slate-400" />
          </RouterLink>
          <RouterLink
            to="/admin/items"
            class="flex items-center justify-between rounded-xl border border-slate-200 p-3.5 text-sm font-semibold text-slate-800 hover:bg-slate-50"
          >
            <span>Tambah atau Ubah Data Barang</span>
            <ArrowRight class="h-4 w-4 text-slate-400" />
          </RouterLink>
          <RouterLink
            to="/admin/stock-in"
            class="flex items-center justify-between rounded-xl border border-slate-200 p-3.5 text-sm font-semibold text-slate-800 hover:bg-slate-50"
          >
            <span>Catat Penambahan Stok (Barang Masuk)</span>
            <ArrowRight class="h-4 w-4 text-slate-400" />
          </RouterLink>
          <RouterLink
            to="/admin/reports"
            class="flex items-center justify-between rounded-xl border border-slate-200 p-3.5 text-sm font-semibold text-slate-800 hover:bg-slate-50"
          >
            <span>Unduh Laporan (PDF / Excel)</span>
            <ArrowRight class="h-4 w-4 text-slate-400" />
          </RouterLink>
        </div>
      </div>
    </div>
  </div>
</template>
