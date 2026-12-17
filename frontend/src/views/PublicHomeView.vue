<script setup>
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import {
  Package,
  Search,
  LogIn,
  ClipboardCheck,
  RotateCcw,
  PlusCircle,
  MapPin,
  Phone,
  LayoutDashboard,
} from 'lucide-vue-next'
import api from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import BaseButton from '@/components/ui/BaseButton.vue'
import StatusBadge from '@/components/ui/StatusBadge.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import BorrowRequestModal from '@/components/public/BorrowRequestModal.vue'
import ReturnRequestModal from '@/components/public/ReturnRequestModal.vue'
import {
  borrowingStatusMeta,
  borrowTypeLabel,
  formatCurrency,
  formatDate,
  returnStatusMeta,
  serviceModeLabel,
} from '@/utils/format'

const auth = useAuthStore()
const toast = useToastStore()

const items = ref([])
const borrowings = ref([])
const publicConfig = ref({})
const loadingItems = ref(true)
const loadingBorrowings = ref(true)

const itemSearch = ref('')
const serviceFilter = ref('all')
const categoryFilter = ref('all')

const trackingSearch = ref('')
const trackingStatusFilter = ref('all')

const borrowModalOpen = ref(false)
const selectedItemForBorrow = ref(null)

const returnModalOpen = ref(false)
const selectedBorrowingForReturn = ref(null)

const categories = computed(() => {
  const set = new Set(items.value.map((it) => it.category).filter(Boolean))
  return ['all', ...Array.from(set)]
})

const filteredItems = computed(() => {
  const q = itemSearch.value.trim().toLowerCase()
  return items.value.filter((it) => {
    const matchSearch =
      !q ||
      it.name.toLowerCase().includes(q) ||
      it.code.toLowerCase().includes(q) ||
      it.category.toLowerCase().includes(q)
    const matchCat = categoryFilter.value === 'all' || it.category === categoryFilter.value
    const matchMode =
      serviceFilter.value === 'all' ||
      (serviceFilter.value === 'borrow' && (it.service_mode === 'borrow' || it.service_mode === 'both')) ||
      (serviceFilter.value === 'rent' && (it.service_mode === 'rent' || it.service_mode === 'both'))
    return matchSearch && matchCat && matchMode
  })
})

const filteredBorrowings = computed(() => {
  const q = trackingSearch.value.trim().toLowerCase()
  return borrowings.value.filter((b) => {
    const matchSearch =
      !q ||
      b.borrower_name.toLowerCase().includes(q) ||
      b.item_name.toLowerCase().includes(q) ||
      b.borrower_phone.toLowerCase().includes(q)
    const matchStatus = trackingStatusFilter.value === 'all' || b.status === trackingStatusFilter.value
    return matchSearch && matchStatus
  })
})

async function loadData() {
  loadingItems.value = true
  loadingBorrowings.value = true
  try {
    const [itemsRes, borrowingsRes, cfgRes] = await Promise.all([
      api.get('/items', { params: { limit: 200 } }),
      api.get('/borrowings', { params: { limit: 100 } }),
      api.get('/public-config'),
    ])
    items.value = itemsRes.data.data || []
    borrowings.value = borrowingsRes.data.data || []
    publicConfig.value = cfgRes.data.data || {}
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal memuat data portal.')
  } finally {
    loadingItems.value = false
    loadingBorrowings.value = false
  }
}

onMounted(loadData)

function openBorrowModal(item = null) {
  selectedItemForBorrow.value = item
  borrowModalOpen.value = true
}

function openReturnModal(borrowing = null) {
  selectedBorrowingForReturn.value = borrowing
  returnModalOpen.value = true
}

function itemActionLabel(item) {
  if (item.stock <= 0) return 'Stok Sedang Habis'
  if (item.service_mode === 'rent') return 'Sewa Barang'
  if (item.service_mode === 'borrow') return 'Pinjam Gratis'
  return 'Pinjam / Sewa'
}

function canRequestReturn(b) {
  return (
    (b.status === 'borrowed' || b.status === 'approved') &&
    b.return_request_status !== 'pending' &&
    b.return_request_status !== 'verified'
  )
}
</script>

<template>
  <div class="min-h-screen bg-slate-50 text-slate-800">
    <!-- Top Header -->
    <header class="sticky top-0 z-30 border-b border-slate-200 bg-white/95 backdrop-blur">
      <div class="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-3.5">
        <div class="flex items-center gap-3">
          <div class="flex h-10 w-10 items-center justify-center rounded-xl bg-emerald-600 text-white shadow-sm">
            <Package class="h-5 w-5" />
          </div>
          <div>
            <h1 class="text-base font-bold text-slate-900 sm:text-lg">Inventaris Desa Cimarangas</h1>
            <p class="text-xs text-slate-500">Layanan Pinjam &amp; Sewa Barang Warga</p>
          </div>
        </div>

        <nav class="flex flex-wrap items-center gap-2">
          <BaseButton size="sm" @click="openBorrowModal(null)">
            <PlusCircle class="h-4 w-4" />
            <span>Ajukan Pinjam/Sewa</span>
          </BaseButton>
          <BaseButton size="sm" variant="outline" @click="openReturnModal(null)">
            <RotateCcw class="h-4 w-4" />
            <span>Kembalikan Barang</span>
          </BaseButton>
          <a
            href="#cek-status"
            class="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
          >
            <ClipboardCheck class="h-4 w-4" />
            <span>Cek Status</span>
          </a>
          <RouterLink
            :to="auth.isAuthenticated ? '/admin' : '/login'"
            class="inline-flex items-center gap-1.5 rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white hover:bg-slate-800"
          >
            <LayoutDashboard v-if="auth.isAuthenticated" class="h-4 w-4" />
            <LogIn v-else class="h-4 w-4" />
            <span>{{ auth.isAuthenticated ? 'Panel Admin' : 'Login Admin' }}</span>
          </RouterLink>
        </nav>
      </div>
    </header>

    <!-- Hero Ringkas -->
    <section class="border-b border-slate-200 bg-white">
      <div class="mx-auto flex max-w-6xl flex-col gap-4 px-4 py-7 sm:flex-row sm:items-center sm:justify-between">
        <div class="max-w-2xl">
          <h2 class="text-2xl font-bold tracking-tight text-slate-900 sm:text-3xl">
            Pinjam atau Sewa Perlengkapan Desa Lebih Mudah
          </h2>
          <p class="mt-2 text-sm leading-relaxed text-slate-600 sm:text-base">
            Pilih barang yang dibutuhkan di bawah ini, isi formulir singkat, lalu pantau persetujuan petugas desa secara langsung.
          </p>
        </div>

        <div
          v-if="publicConfig?.admin_whatsapp_number"
          class="flex items-center gap-2.5 self-start rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-2.5 text-xs text-emerald-900 sm:self-center"
        >
          <Phone class="h-4 w-4 shrink-0 text-emerald-700" />
          <div>
            <p class="font-semibold">Butuh Bantuan Petugas?</p>
            <p class="text-emerald-700">WhatsApp: {{ publicConfig.admin_whatsapp_number }}</p>
          </div>
        </div>
      </div>
    </section>

    <main class="mx-auto max-w-6xl space-y-12 px-4 py-8">
      <!-- Katalog Barang -->
      <section id="katalog">
        <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h2 class="text-lg font-bold text-slate-900 sm:text-xl">Daftar Barang Desa</h2>
            <p class="text-sm text-slate-500">Pilih barang yang tersedia untuk diajukan.</p>
          </div>

          <!-- Filter Mode Layanan -->
          <div class="flex flex-wrap items-center gap-2">
            <button
              v-for="tab in [
                { key: 'all', label: 'Semua' },
                { key: 'borrow', label: 'Bisa Dipinjam' },
                { key: 'rent', label: 'Bisa Disewa' },
              ]"
              :key="tab.key"
              type="button"
              class="rounded-full border px-3.5 py-1.5 text-xs font-semibold transition sm:text-sm"
              :class="serviceFilter === tab.key
                ? 'border-emerald-600 bg-emerald-600 text-white'
                : 'border-slate-300 bg-white text-slate-700 hover:bg-slate-100'"
              @click="serviceFilter = tab.key"
            >
              {{ tab.label }}
            </button>
          </div>
        </div>

        <!-- Bar Pencarian & Kategori -->
        <div class="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
          <div class="relative sm:col-span-2">
            <Search class="pointer-events-none absolute left-3.5 top-3 h-4 w-4 text-slate-400" />
            <input
              v-model="itemSearch"
              type="text"
              placeholder="Cari nama barang... (contoh: tenda, kursi, proyektor)"
              class="w-full rounded-xl border border-slate-300 bg-white py-2.5 pl-10 pr-4 text-sm text-slate-900 placeholder:text-slate-400"
            />
          </div>

          <select
            v-model="categoryFilter"
            class="rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900"
          >
            <option value="all">Semua Kategori</option>
            <option v-for="cat in categories.slice(1)" :key="cat" :value="cat">
              {{ cat }}
            </option>
          </select>
        </div>

        <!-- Loading Skeleton -->
        <div v-if="loadingItems" class="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <div v-for="n in 6" :key="n" class="h-72 animate-pulse rounded-2xl border border-slate-200 bg-white p-4" />
        </div>

        <!-- Empty State -->
        <EmptyState
          v-else-if="filteredItems.length === 0"
          class="mt-6"
          title="Barang tidak ditemukan"
          description="Coba ubah kata kunci pencarian atau pilih filter 'Semua'."
        />

        <!-- Grid Kartu Barang -->
        <div v-else class="mt-6 grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3">
          <article
            v-for="item in filteredItems"
            :key="item.id"
            class="flex flex-col overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm transition hover:shadow-md"
          >
            <div class="relative h-44 bg-slate-100">
              <img
                v-if="item.image_url"
                :src="item.image_url"
                :alt="item.name"
                class="h-full w-full object-cover"
              />
              <div v-else class="flex h-full w-full items-center justify-center text-slate-300">
                <Package class="h-14 w-14" />
              </div>

              <div class="absolute left-3 top-3">
                <StatusBadge :variant="item.stock > 0 ? 'success' : 'danger'">
                  {{ item.stock > 0 ? `Tersedia ${item.stock} unit` : 'Stok Habis' }}
                </StatusBadge>
              </div>
            </div>

            <div class="flex flex-1 flex-col p-4">
              <div class="flex items-start justify-between gap-2">
                <span class="rounded-md bg-slate-100 px-2 py-0.5 text-[11px] font-medium text-slate-600">
                  {{ item.category }}
                </span>
                <span class="text-xs font-medium text-slate-500">{{ serviceModeLabel(item.service_mode) }}</span>
              </div>

              <h3 class="mt-2 text-base font-bold text-slate-900">{{ item.name }}</h3>

              <p v-if="item.location" class="mt-1 flex items-center gap-1 text-xs text-slate-500">
                <MapPin class="h-3.5 w-3.5 shrink-0" />
                <span>{{ item.location }}</span>
              </p>

              <div class="mt-4 flex items-center justify-between border-t border-slate-100 pt-3">
                <div>
                  <p class="text-[11px] text-slate-500">Biaya</p>
                  <p v-if="item.service_mode === 'borrow'" class="text-sm font-bold text-emerald-700">
                    Gratis
                  </p>
                  <p v-else class="text-sm font-bold text-slate-900">
                    {{ formatCurrency(item.price) }} <span class="text-xs font-normal text-slate-500">/ hari</span>
                  </p>
                </div>

                <BaseButton
                  size="sm"
                  :disabled="item.stock <= 0"
                  @click="openBorrowModal(item)"
                >
                  {{ itemActionLabel(item) }}
                </BaseButton>
              </div>
            </div>
          </article>
        </div>
      </section>

      <!-- Bagian Cek Status Peminjaman -->
      <section id="cek-status" class="scroll-mt-24">
        <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h2 class="text-lg font-bold text-slate-900 sm:text-xl">Cek Status Peminjaman &amp; Sewa</h2>
            <p class="text-sm text-slate-500">Lihat apakah pengajuan Anda sudah disetujui atau ajukan pengembalian barang.</p>
          </div>
          <BaseButton size="sm" variant="outline" @click="loadData">Muat Ulang</BaseButton>
        </div>

        <div class="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
          <div class="relative sm:col-span-2">
            <Search class="pointer-events-none absolute left-3.5 top-3 h-4 w-4 text-slate-400" />
            <input
              v-model="trackingSearch"
              type="text"
              placeholder="Cari nama Anda, nama barang, atau nomor HP..."
              class="w-full rounded-xl border border-slate-300 bg-white py-2.5 pl-10 pr-4 text-sm text-slate-900 placeholder:text-slate-400"
            />
          </div>

          <select
            v-model="trackingStatusFilter"
            class="rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900"
          >
            <option value="all">Semua Status</option>
            <option value="pending">Menunggu Persetujuan Admin</option>
            <option value="borrowed">Sedang Dipinjam</option>
            <option value="returned">Selesai Dikembalikan</option>
            <option value="rejected">Ditolak</option>
          </select>
        </div>

        <div v-if="loadingBorrowings" class="mt-5 space-y-3">
          <div v-for="n in 3" :key="n" class="h-24 animate-pulse rounded-2xl border border-slate-200 bg-white" />
        </div>

        <EmptyState
          v-else-if="filteredBorrowings.length === 0"
          class="mt-5"
          title="Belum ada catatan pengajuan"
          description="Pengajuan pinjam atau sewa barang dari warga akan muncul di sini."
        />

        <div v-else class="mt-5 space-y-3">
          <div
            v-for="b in filteredBorrowings"
            :key="b.id"
            class="flex flex-col justify-between gap-4 rounded-2xl border border-slate-200 bg-white p-4 shadow-sm sm:flex-row sm:items-center"
          >
            <div class="space-y-1.5">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-xs font-semibold text-slate-400">#{{ b.id }}</span>
                <StatusBadge :variant="borrowingStatusMeta(b.status).variant">
                  {{ borrowingStatusMeta(b.status).label }}
                </StatusBadge>
                <span class="rounded-md bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-700">
                  {{ borrowTypeLabel(b.borrow_type) }}
                </span>
                <StatusBadge
                  v-if="b.return_request_status && b.return_request_status !== 'none'"
                  :variant="returnStatusMeta(b.return_request_status).variant"
                >
                  {{ returnStatusMeta(b.return_request_status).label }}
                </StatusBadge>
              </div>

              <h3 class="text-base font-bold text-slate-900">
                {{ b.item_name }} <span class="font-medium text-slate-500">({{ b.quantity }} unit)</span>
              </h3>

              <p class="text-sm text-slate-600">
                Pemohon: <strong class="text-slate-800">{{ b.borrower_name }}</strong>
                <span class="mx-1.5 text-slate-300">•</span>
                Jadwal: {{ formatDate(b.borrow_date || b.requested_borrow_date) }} s.d. {{ formatDate(b.expected_return) }}
              </p>

              <p v-if="b.borrow_type === 'penyewaan'" class="text-xs font-medium text-emerald-700">
                Biaya sewa: {{ formatCurrency(b.rental_total_price) }}
              </p>
            </div>

            <div class="flex shrink-0 items-center gap-2">
              <BaseButton
                v-if="canRequestReturn(b)"
                size="sm"
                variant="outline"
                @click="openReturnModal(b)"
              >
                <RotateCcw class="h-4 w-4" />
                <span>Ajukan Pengembalian</span>
              </BaseButton>
            </div>
          </div>
        </div>
      </section>
    </main>

    <BorrowRequestModal
      :open="borrowModalOpen"
      :items="items"
      :initial-item="selectedItemForBorrow"
      :public-config="publicConfig"
      @close="borrowModalOpen = false"
      @submitted="loadData"
    />

    <ReturnRequestModal
      :open="returnModalOpen"
      :borrowing="selectedBorrowingForReturn"
      :items="items"
      @close="returnModalOpen = false"
      @submitted="loadData"
    />
  </div>
</template>
