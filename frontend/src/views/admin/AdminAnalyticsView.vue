<script setup>
import { computed, onMounted, ref } from 'vue'
import api from '@/services/api'
import { useToastStore } from '@/stores/toast'
import { formatCurrency } from '@/utils/format'

const toast = useToastStore()
const loading = ref(true)
const summary = ref({
  monthly_stats: [],
  category_counts: [],
  verified_rental_total: 0,
})

onMounted(async () => {
  loading.value = true
  try {
    const { data } = await api.get('/dashboard/summary')
    summary.value = data.data
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal memuat analitik.')
  } finally {
    loading.value = false
  }
})

const maxBarValue = computed(() => {
  let max = 1
  for (const m of summary.value.monthly_stats || []) {
    max = Math.max(max, m.stock_in, m.stock_out, m.borrowings)
  }
  return max
})

const maxCategoryStock = computed(() => {
  let max = 1
  for (const c of summary.value.category_counts || []) {
    max = Math.max(max, c.total_stock)
  }
  return max
})

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des']
function monthLabel(value) {
  const [y, m] = String(value || '').split('-')
  if (!y || !m) return value
  return `${MONTHS[Number(m) - 1]} ${y.slice(2)}`
}
</script>

<template>
  <div class="space-y-6">
    <div v-if="loading" class="h-64 animate-pulse rounded-2xl border border-slate-200 bg-white" />

    <template v-else>
      <!-- Tren Bulanan -->
      <div class="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 class="text-base font-bold text-slate-900">Grafik Aktivitas 6 Bulan Terakhir</h2>
            <p class="text-xs text-slate-500">Perbandingan barang masuk, barang keluar, dan pengajuan warga.</p>
          </div>
          <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs font-medium">
            <span class="flex items-center gap-1.5"><span class="h-3 w-3 rounded bg-emerald-500" /> Barang Masuk</span>
            <span class="flex items-center gap-1.5"><span class="h-3 w-3 rounded bg-amber-500" /> Barang Keluar</span>
            <span class="flex items-center gap-1.5"><span class="h-3 w-3 rounded bg-sky-500" /> Pengajuan</span>
          </div>
        </div>

        <div class="mt-6 grid grid-cols-6 items-end gap-1.5 sm:gap-5">
          <div
            v-for="m in summary.monthly_stats"
            :key="m.month"
            class="flex flex-col items-center gap-2"
          >
            <div class="flex h-44 w-full items-end justify-center gap-0.5 rounded-xl bg-slate-50 px-1 pt-4 sm:gap-1.5 sm:px-2">
              <div
                class="w-2 rounded-t bg-emerald-500 transition-all sm:w-4"
                :style="{ height: `${Math.max(4, (m.stock_in / maxBarValue) * 100)}%` }"
                :title="`Masuk: ${m.stock_in}`"
              />
              <div
                class="w-2 rounded-t bg-amber-500 transition-all sm:w-4"
                :style="{ height: `${Math.max(4, (m.stock_out / maxBarValue) * 100)}%` }"
                :title="`Keluar: ${m.stock_out}`"
              />
              <div
                class="w-2 rounded-t bg-sky-500 transition-all sm:w-4"
                :style="{ height: `${Math.max(4, (m.borrowings / maxBarValue) * 100)}%` }"
                :title="`Pengajuan: ${m.borrowings}`"
              />
            </div>
            <span class="text-xs font-semibold text-slate-700">{{ monthLabel(m.month) }}</span>
            <span class="hidden text-[11px] text-emerald-700 sm:block">{{ formatCurrency(m.rental_income) }}</span>
          </div>
        </div>
      </div>

      <!-- Distribusi Kategori -->
      <div class="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm">
        <h2 class="text-base font-bold text-slate-900">Sebaran Stok per Kategori</h2>
        <p class="text-xs text-slate-500">Jumlah jenis barang dan total unit tersedia pada setiap kategori.</p>

        <div class="mt-5 space-y-4">
          <div v-for="cat in summary.category_counts" :key="cat.category" class="space-y-1.5">
            <div class="flex justify-between text-sm">
              <span class="font-medium text-slate-800">{{ cat.category }} ({{ cat.item_count }} jenis)</span>
              <span class="font-semibold text-slate-900">{{ cat.total_stock }} unit</span>
            </div>
            <div class="h-3 overflow-hidden rounded-full bg-slate-100">
              <div
                class="h-full rounded-full bg-emerald-600 transition-all"
                :style="{ width: `${Math.max(5, (cat.total_stock / maxCategoryStock) * 100)}%` }"
              />
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>
