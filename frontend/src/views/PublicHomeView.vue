<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import {
  Package,
  Search,
  LogIn,
  RotateCcw,
  PlusCircle,
  MapPin,
  Phone,
  LayoutDashboard,
  Leaf,
  ArrowRight,
  Trees,
  MessageCircle,
  HandHeart,
  Menu,
  X,
} from 'lucide-vue-next'
import api from '@/services/api'
import { itemImage, itemImageCredit } from '@/utils/itemImage'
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
const loadingBorrowings = ref(false)

const itemSearch = ref('')
const serviceFilter = ref('all')
const categoryFilter = ref('all')

// Cek status: warga memasukkan nomor HP sendiri, server hanya mengembalikan
// pengajuan milik nomor tersebut dengan data pribadi yang sudah disamarkan.
const trackingPhone = ref('')
const trackedPhone = ref('')
const trackingError = ref('')
const trackingStatusFilter = ref('all')

const mobileMenuOpen = ref(false)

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
  const matched = items.value.filter((it) => {
    const matchSearch =
      !q ||
      it.name.toLowerCase().includes(q) ||
      it.code.toLowerCase().includes(q) ||
      it.category.toLowerCase().includes(q)
    const matchCat = categoryFilter.value === 'all' || it.category === categoryFilter.value
    const matchMode = serviceFilter.value === 'all' || it.service_mode === serviceFilter.value
    return matchSearch && matchCat && matchMode
  })
  // Barang yang habis ditaruh paling belakang; urutan lainnya tetap.
  return [...matched.filter((it) => it.stock > 0), ...matched.filter((it) => it.stock <= 0)]
})

const filteredBorrowings = computed(() =>
  borrowings.value.filter((b) => trackingStatusFilter.value === 'all' || b.status === trackingStatusFilter.value),
)

// Nomor urut permintaan: jawaban lama yang datang terlambat tidak menimpa stok terbaru.
let itemsRequestId = 0

async function loadData() {
  loadingItems.value = true
  const requestId = ++itemsRequestId
  try {
    const [itemsRes, cfgRes] = await Promise.all([
      api.get('/items', { params: { limit: 200 } }),
      api.get('/public-config'),
    ])
    if (requestId === itemsRequestId) items.value = itemsRes.data.data || []
    publicConfig.value = cfgRes.data.data || {}
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal memuat data portal.')
  } finally {
    loadingItems.value = false
  }
}

// Segarkan stok diam-diam: tanpa skeleton, filter/scroll/formulir yang terbuka tidak berubah.
async function refreshItems() {
  const requestId = ++itemsRequestId
  try {
    const { data } = await api.get('/items', { params: { limit: 200 } })
    if (requestId === itemsRequestId) items.value = data.data || []
  } catch {
    // Gagal sesekali tidak perlu mengganggu warga; dicoba lagi pada putaran berikutnya.
  }
}

const STOCK_REFRESH_MS = 15000
let stockTimer = null

function stopStockRefresh() {
  clearInterval(stockTimer)
  stockTimer = null
}

function startStockRefresh() {
  stopStockRefresh()
  stockTimer = setInterval(refreshLiveData, STOCK_REFRESH_MS)
}

function onVisibilityChange() {
  if (document.hidden) {
    stopStockRefresh()
  } else {
    refreshLiveData()
    startStockRefresh()
  }
}

// Stok barang + daftar Cek Status (jika warga sedang memantau sebuah nomor HP).
function refreshLiveData() {
  refreshItems()
  // Jangan menyela pencarian nomor yang sedang dimuat.
  if (trackedPhone.value && !loadingBorrowings.value) loadTracking(trackedPhone.value, { silent: true })
}

// Setelah mengajukan pengembalian, tampilkan status terbaru untuk nomor HP tersebut.
function onReturnSubmitted(phone) {
  refreshItems()
  if (!phone) return
  trackingPhone.value = phone
  loadTracking(phone, { silent: phone === trackedPhone.value })
}

// silent: perbarui daftar tanpa skeleton dan tanpa pesan galat (dipakai penyegaran otomatis).
let trackingRequestId = 0

async function loadTracking(phone, { silent = false } = {}) {
  const digits = String(phone || '').replace(/\D/g, '')
  if (digits.length < 9) {
    trackingError.value = 'Masukkan nomor HP/WhatsApp yang dipakai saat mengajukan.'
    return
  }
  const requestId = ++trackingRequestId
  if (!silent) {
    trackingError.value = ''
    loadingBorrowings.value = true
  }
  try {
    const { data } = await api.get('/borrowings', { params: { phone, limit: 100 } })
    if (requestId !== trackingRequestId) return
    borrowings.value = data.data || []
    trackedPhone.value = phone
  } catch (err) {
    if (silent || requestId !== trackingRequestId) return
    borrowings.value = []
    trackingError.value = err.friendlyMessage || 'Gagal memuat status pengajuan.'
  } finally {
    if (requestId === trackingRequestId) loadingBorrowings.value = false
  }
}

function submitTracking() {
  loadTracking(trackingPhone.value.trim())
}

// Setelah mengajukan, langsung tampilkan status pengajuan untuk nomor HP tersebut.
function onBorrowSubmitted(created) {
  if (created?.borrower_phone) {
    trackingPhone.value = created.borrower_phone
    trackedPhone.value = created.borrower_phone
    loadTracking(created.borrower_phone)
  }
  refreshItems()
}

function resetTracking() {
  trackingRequestId += 1
  loadingBorrowings.value = false
  trackingPhone.value = ''
  trackedPhone.value = ''
  borrowings.value = []
  trackingError.value = ''
}

onMounted(() => {
  loadData()
  if (!document.hidden) startStockRefresh()
  document.addEventListener('visibilitychange', onVisibilityChange)
})

onBeforeUnmount(() => {
  stopStockRefresh()
  document.removeEventListener('visibilitychange', onVisibilityChange)
})

function openBorrowModal(item = null) {
  selectedItemForBorrow.value = item
  borrowModalOpen.value = true
}

function openReturnModal(borrowing = null) {
  mobileMenuOpen.value = false
  selectedBorrowingForReturn.value = borrowing
  returnModalOpen.value = true
}

const availableCount = computed(() => items.value.filter((it) => it.stock > 0).length)
const categoryCount = computed(() => categories.value.length - 1)

const waLink = computed(() => {
  const raw = String(publicConfig.value?.admin_whatsapp_number || '').replace(/\D/g, '')
  if (!raw) return ''
  const normalized = raw.startsWith('0') ? `62${raw.slice(1)}` : raw
  return `https://wa.me/${normalized}`
})

// Foto contoh berlisensi CC BY wajib mencantumkan nama fotografer.
const photoCredits = computed(() => [...new Set(items.value.map(itemImageCredit).filter(Boolean))])

const howToSteps = [
  { title: 'Pilih barang', text: 'Cari di katalog dan cek stoknya.' },
  { title: 'Isi data diri', text: 'Nama, nomor HP, dan tanggal pakai.' },
  { title: 'Bayar QRIS', text: 'Khusus barang sewa; barang pinjam gratis.' },
  { title: 'Tunggu persetujuan', text: 'Pantau lewat Cek Status di bawah.' },
]

function scrollToKatalog() {
  mobileMenuOpen.value = false
  document.getElementById('katalog')?.scrollIntoView({ behavior: 'smooth' })
}

function stockLabel(item) {
  if (item.stock <= 0) return 'Habis / sedang dipinjam'
  const borrowed = item.borrowed_quantity || 0
  if (borrowed > 0) return `Tersedia ${item.stock} dari ${item.stock + borrowed} unit`
  return `Tersedia ${item.stock} unit`
}

function itemActionLabel(item) {
  if (item.stock <= 0) return 'Stok Sedang Habis'
  if (item.service_mode === 'rent') return 'Sewa Barang'
  return 'Pinjam Gratis'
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
  <div class="min-h-screen text-slate-800">
    <!-- ================= HERO + NAVBAR ================= -->
    <section class="relative px-3 pt-3 sm:px-5 sm:pt-5">
      <div class="relative overflow-hidden rounded-[2rem] shadow-soft">
        <img
          src="/images/hero-desa.webp"
          alt="Panorama pegunungan dan hutan pinus Desa Campaka Mulya, Kabupaten Bandung"
          class="absolute inset-0 h-full w-full object-cover"
        />
        <div class="absolute inset-0 bg-gradient-to-r from-emerald-950/80 via-emerald-950/45 to-transparent" />
        <div class="absolute inset-x-0 bottom-0 h-40 bg-gradient-to-t from-emerald-950/60 to-transparent" />

        <!-- Navbar mengambang -->
        <header class="relative z-20 px-3 pt-3 sm:px-5 sm:pt-5">
          <div
            class="mx-auto flex max-w-6xl 2xl:max-w-7xl items-center justify-between gap-3 rounded-full bg-white/90 px-4 py-2.5 shadow-soft backdrop-blur sm:px-6"
          >
            <a href="#" class="flex items-center gap-2.5">
              <span class="flex h-9 w-9 items-center justify-center rounded-full bg-emerald-700 text-white">
                <Leaf class="h-5 w-5" />
              </span>
              <span class="leading-tight">
                <span class="block whitespace-nowrap font-display text-base font-bold text-emerald-800 sm:text-lg">Campaka Mulya</span>
                <span class="block text-[10px] font-medium uppercase tracking-wider text-slate-500">
                  Inventaris Desa
                </span>
              </span>
            </a>

            <nav class="hidden items-center gap-7 text-sm font-semibold text-slate-700 md:flex">
              <a href="#" class="hover:text-emerald-700">Beranda</a>
              <a href="#katalog" class="hover:text-emerald-700">Katalog Barang</a>
              <a href="#cek-status" class="hover:text-emerald-700">Cek Status</a>
              <button type="button" class="font-semibold hover:text-emerald-700" @click="openReturnModal(null)">
                Pengembalian
              </button>
            </nav>

            <div class="flex shrink-0 items-center gap-2">
            <RouterLink
              :title="auth.isAuthenticated ? 'Panel Admin' : 'Login Admin'"
              :to="auth.isAuthenticated ? '/admin' : '/login'"
              class="inline-flex shrink-0 items-center gap-1.5 rounded-full bg-emerald-700 px-3 py-2.5 text-xs sm:px-4 sm:py-2 font-semibold text-white transition hover:bg-emerald-800 sm:text-sm"
            >
              <LayoutDashboard v-if="auth.isAuthenticated" class="h-4 w-4" />
              <LogIn v-else class="h-4 w-4" />
              <span class="hidden sm:inline">{{ auth.isAuthenticated ? 'Panel Admin' : 'Login Admin' }}</span>
            </RouterLink>
            <button
              type="button"
              class="inline-flex h-9 w-9 items-center justify-center rounded-full border border-slate-200 text-slate-700 transition hover:bg-emerald-50 md:hidden"
              :aria-expanded="mobileMenuOpen"
              aria-controls="menu-hp"
              :aria-label="mobileMenuOpen ? 'Tutup menu' : 'Buka menu'"
              @click="mobileMenuOpen = !mobileMenuOpen"
            >
              <X v-if="mobileMenuOpen" class="h-5 w-5" />
              <Menu v-else class="h-5 w-5" />
            </button>
            </div>
          </div>

          <!-- Menu navigasi untuk layar HP -->
          <nav
            v-if="mobileMenuOpen"
            id="menu-hp"
            class="mx-auto mt-2 flex max-w-6xl flex-col rounded-3xl bg-white/95 p-2 text-sm font-semibold text-slate-700 shadow-soft backdrop-blur md:hidden"
          >
            <a href="#" class="rounded-2xl px-4 py-3 hover:bg-emerald-50" @click="mobileMenuOpen = false">Beranda</a>
            <a href="#katalog" class="rounded-2xl px-4 py-3 hover:bg-emerald-50" @click="mobileMenuOpen = false">Katalog Barang</a>
            <a href="#cek-status" class="rounded-2xl px-4 py-3 hover:bg-emerald-50" @click="mobileMenuOpen = false">Cek Status</a>
            <button type="button" class="rounded-2xl px-4 py-3 text-left hover:bg-emerald-50" @click="openReturnModal(null)">
              Pengembalian
            </button>
          </nav>
        </header>

        <!-- Isi hero -->
        <div class="relative z-10 mx-auto max-w-6xl 2xl:max-w-7xl px-6 pb-28 pt-16 sm:px-10 sm:pb-36 sm:pt-24">
          <span
            class="inline-flex items-center gap-2 rounded-full bg-emerald-600/90 px-3.5 py-1.5 text-xs font-semibold text-white"
          >
            <MapPin class="h-3.5 w-3.5" />
            Desa Campaka Mulya · Kabupaten Bandung
          </span>

          <h1 class="mt-5 max-w-2xl font-display text-4xl font-bold leading-tight text-white sm:text-5xl lg:text-6xl">
            Pinjam &amp; Sewa Perlengkapan Desa dengan Mudah
          </h1>
          <div class="mt-8 flex flex-wrap items-center gap-3">
            <button
              type="button"
              class="inline-flex items-center gap-2 rounded-full bg-white px-5 py-2.5 text-sm font-bold text-emerald-800 shadow-sm transition hover:bg-emerald-50"
              @click="openBorrowModal(null)"
            >
              <PlusCircle class="h-4 w-4" />
              Ajukan Pinjam / Sewa
            </button>
            <button
              type="button"
              class="inline-flex items-center gap-2 rounded-full border border-white/70 px-5 py-2.5 text-sm font-semibold text-white transition hover:bg-white/10"
              @click="scrollToKatalog"
            >
              Lihat Katalog
              <ArrowRight class="h-4 w-4" />
            </button>
          </div>
        </div>
      </div>

      <!-- Bar pencarian mengambang -->
      <div class="relative z-20 mx-auto -mt-12 max-w-4xl 2xl:max-w-5xl px-2 sm:-mt-10">
        <div class="rounded-[2rem] bg-sage-300 p-2.5 shadow-soft sm:rounded-full">
          <form
            class="flex flex-col gap-2 sm:flex-row sm:items-center"
            @submit.prevent="scrollToKatalog"
          >
            <div class="flex flex-1 flex-col gap-2 rounded-[1.5rem] bg-white px-2 py-1 sm:flex-row sm:items-center sm:rounded-full">
              <div class="relative flex-1">
                <Search class="pointer-events-none absolute left-3 top-3 h-4 w-4 text-slate-400" />
                <input
                  v-model="itemSearch"
                  type="text"
                  placeholder="Cari barang: tenda, kursi, sound system..."
                  class="w-full rounded-full border-0 bg-transparent py-2.5 pl-9 pr-3 text-sm text-slate-900 placeholder:text-slate-400"
                />
              </div>
              <div class="hidden h-6 w-px bg-slate-200 sm:block" />
              <select
                v-model="categoryFilter"
                class="rounded-full border-0 bg-transparent px-3 py-2.5 text-sm text-slate-700 sm:w-48"
              >
                <option value="all">Semua Kategori</option>
                <option v-for="cat in categories.slice(1)" :key="cat" :value="cat">{{ cat }}</option>
              </select>
            </div>
            <button
              type="submit"
              class="rounded-full bg-emerald-700 px-6 py-3 text-sm font-bold text-white transition hover:bg-emerald-800"
            >
              Cari Barang
            </button>
          </form>
        </div>
      </div>
    </section>

    <!-- ================= SELAMAT DATANG ================= -->
    <section class="mx-auto grid max-w-6xl 2xl:max-w-7xl items-center gap-10 px-5 py-16 md:grid-cols-2 md:pb-20 md:pt-28">
      <div class="relative mx-auto w-full max-w-md md:mx-0">
        <div class="overflow-hidden rounded-3xl border-[6px] border-white shadow-soft">
          <img
            src="/images/bukit-desa.jpg"
            alt="Perbukitan hijau di Kabupaten Bandung"
            class="h-72 w-full object-cover object-center"
          />
        </div>
        <div
          class="absolute -left-4 -top-5 flex h-20 w-20 flex-col items-center justify-center rounded-full border-4 border-cream bg-emerald-700 text-white shadow-soft"
        >
          <Trees class="h-6 w-6" />
          <span class="mt-0.5 text-[10px] font-semibold">Desa Asri</span>
        </div>
        <div
          class="absolute -bottom-5 -right-3 flex items-center gap-3 rounded-2xl bg-white px-4 py-3 shadow-soft"
        >
          <span class="flex h-10 w-10 items-center justify-center rounded-full bg-amber-100 text-amber-700">
            <HandHeart class="h-5 w-5" />
          </span>
          <div class="leading-tight">
            <p class="text-sm font-extrabold text-emerald-800">Kabupaten Bandung</p>
            <p class="text-[11px] text-slate-500">Jawa Barat</p>
          </div>
        </div>
      </div>

      <div>
        <h2 class="font-display text-3xl font-bold leading-snug text-emerald-950 sm:text-4xl">
          Selamat Datang di Desa Campaka Mulya
        </h2>
        <p class="mt-3 text-sm leading-relaxed text-slate-600 sm:text-base">
          Warga bisa meminjam atau menyewa perlengkapan milik desa untuk hajatan, rapat, dan kegiatan
          kampung tanpa perlu membuat akun.
        </p>

        <ol class="mt-5 grid gap-3 sm:grid-cols-2">
          <li v-for="(step, i) in howToSteps" :key="step.title" class="flex gap-3">
            <span
              class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-emerald-700 text-xs font-bold text-white"
            >
              {{ i + 1 }}
            </span>
            <span class="leading-snug">
              <span class="block text-sm font-bold text-slate-900">{{ step.title }}</span>
              <span class="block text-xs text-slate-500">{{ step.text }}</span>
            </span>
          </li>
        </ol>

        <div class="mt-6 grid grid-cols-3 gap-3">
          <div class="rounded-2xl bg-white p-3 text-center shadow-sm">
            <p class="text-xl font-extrabold text-emerald-800">{{ items.length }}</p>
            <p class="text-[11px] text-slate-500">Total barang</p>
          </div>
          <div class="rounded-2xl bg-white p-3 text-center shadow-sm">
            <p class="text-xl font-extrabold text-emerald-800">{{ availableCount }}</p>
            <p class="text-[11px] text-slate-500">Siap dipinjam</p>
          </div>
          <div class="rounded-2xl bg-white p-3 text-center shadow-sm">
            <p class="text-xl font-extrabold text-emerald-800">{{ categoryCount }}</p>
            <p class="text-[11px] text-slate-500">Kategori</p>
          </div>
        </div>

        <div class="mt-7 flex flex-wrap items-center gap-4">
          <BaseButton @click="openBorrowModal(null)">
            <PlusCircle class="h-4 w-4" />
            <span>Ajukan Sekarang</span>
          </BaseButton>
          <a
            v-if="waLink"
            :href="waLink"
            target="_blank"
            rel="noopener"
            class="inline-flex items-center gap-2 text-sm font-semibold text-emerald-700 hover:text-emerald-900"
          >
            <MessageCircle class="h-4 w-4" />
            Tanya Petugas via WhatsApp
          </a>
        </div>
      </div>
    </section>

    <!-- ================= KATALOG ================= -->
    <section id="katalog" class="scroll-mt-6 bg-sage-100/60 py-16 backdrop-blur-sm">
      <div class="mx-auto max-w-6xl 2xl:max-w-7xl px-5">
        <div class="text-center">
          <h2 class="font-display text-3xl font-bold text-emerald-950 sm:text-4xl">
            Perlengkapan Milik Desa
          </h2>
        </div>

        <div class="mt-7 flex flex-wrap items-center justify-center gap-2">
          <button
            v-for="tab in [
              { key: 'all', label: 'Semua' },
              { key: 'borrow', label: 'Bisa Dipinjam' },
              { key: 'rent', label: 'Bisa Disewa' },
            ]"
            :key="tab.key"
            type="button"
            class="rounded-full px-4 py-2 text-xs font-semibold transition sm:text-sm"
            :class="serviceFilter === tab.key
              ? 'bg-emerald-700 text-white shadow-sm'
              : 'bg-white text-slate-700 hover:bg-emerald-50'"
            @click="serviceFilter = tab.key"
          >
            {{ tab.label }}
          </button>
        </div>

        <div v-if="loadingItems" class="mt-8 grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3 2xl:grid-cols-4">
          <div v-for="n in 6" :key="n" class="h-80 animate-pulse rounded-3xl bg-white/70" />
        </div>

        <EmptyState
          v-else-if="filteredItems.length === 0"
          class="mt-8"
          title="Barang tidak ditemukan"
          description=""
        />

        <!-- Flex rata tengah agar katalog yang isinya sedikit tidak menumpuk di kiri. -->
        <div v-else class="mt-8 flex flex-wrap justify-center gap-6">
          <article
            v-for="item in filteredItems"
            :key="item.id"
            class="group flex w-full flex-col sm:w-[calc((100%-1.5rem)/2)] lg:w-[calc((100%-3rem)/3)] 2xl:w-[calc((100%-4.5rem)/4)] overflow-hidden rounded-3xl p-3 shadow-sm transition"
            :class="item.stock > 0 ? 'bg-white hover:-translate-y-1 hover:shadow-soft' : 'bg-white/75'"
          >
            <div class="relative h-48 overflow-hidden rounded-2xl bg-sage-50">
              <img
                v-if="itemImage(item)"
                :src="itemImage(item)"
                :alt="item.name"
                :title="itemImageCredit(item) ? `Foto: ${itemImageCredit(item)}` : undefined"
                class="h-full w-full object-cover transition duration-500"
                :class="item.stock > 0 ? 'group-hover:scale-105' : 'opacity-60 grayscale'"
              />
              <div v-else class="flex h-full w-full items-center justify-center text-emerald-200">
                <Package class="h-14 w-14" />
              </div>

              <div class="absolute left-3 top-3">
                <StatusBadge :variant="item.stock > 0 ? 'success' : 'neutral'">
                  {{ stockLabel(item) }}
                </StatusBadge>
              </div>
            </div>

            <div class="flex flex-1 flex-col px-2 pb-1 pt-4">
              <div class="flex items-center justify-between gap-2">
                <span class="rounded-full bg-sage-100 px-2.5 py-0.5 text-[11px] font-semibold text-emerald-800">
                  {{ item.category }}
                </span>
                <span class="text-xs font-medium text-slate-500">{{ serviceModeLabel(item.service_mode) }}</span>
              </div>

              <h3 class="mt-2.5 text-lg font-bold text-slate-900">{{ item.name }}</h3>

              <p v-if="item.location" class="mt-1 flex items-center gap-1 text-xs text-slate-500">
                <MapPin class="h-3.5 w-3.5 shrink-0" />
                <span>{{ item.location }}</span>
              </p>

              <div class="mt-auto flex items-center justify-between pt-4">
                <div>
                  <p class="text-[11px] text-slate-500">Biaya</p>
                  <p v-if="item.service_mode === 'borrow'" class="text-sm font-bold text-emerald-700">Gratis</p>
                  <p v-else class="text-sm font-bold text-slate-900">
                    {{ formatCurrency(item.price) }} <span class="text-xs font-normal text-slate-500">/ hari</span>
                  </p>
                </div>

                <BaseButton size="sm" :disabled="item.stock <= 0" @click="openBorrowModal(item)">
                  {{ itemActionLabel(item) }}
                </BaseButton>
              </div>
            </div>
          </article>
        </div>
      </div>
    </section>

    <!-- ================= CEK STATUS ================= -->
    <section id="cek-status" class="mx-auto max-w-3xl scroll-mt-6 px-5 py-16">
      <div class="text-center">
        <h2 class="font-display text-3xl font-bold text-emerald-950">Cek Status Pengajuan</h2>
        <p class="mt-2 text-sm text-slate-600">Masukkan nomor HP yang dipakai saat mengajukan.</p>
      </div>

      <form class="mt-6 flex flex-col gap-2 rounded-3xl bg-white p-2.5 shadow-soft sm:flex-row sm:rounded-full" @submit.prevent="submitTracking">
        <div class="relative flex-1">
          <Phone class="pointer-events-none absolute left-4 top-3 h-4 w-4 text-slate-400" />
          <input
            v-model="trackingPhone"
            type="tel"
            inputmode="tel"
            autocomplete="tel"
            placeholder="Contoh: 0812 3456 7890"
            class="w-full rounded-full border-0 bg-cream py-2.5 pl-11 pr-4 text-sm text-slate-900 placeholder:text-slate-400"
          />
        </div>
        <BaseButton type="submit" :loading="loadingBorrowings">
          <Search v-if="!loadingBorrowings" class="h-4 w-4" />
          <span>Cek Status</span>
        </BaseButton>
      </form>

      <p v-if="trackingError" class="mt-3 text-center text-sm font-medium text-red-600">{{ trackingError }}</p>

      <template v-if="trackedPhone && !trackingError">
        <div class="mt-6 flex flex-wrap items-center justify-between gap-2">
          <select
            v-model="trackingStatusFilter"
            class="rounded-full border border-slate-200 bg-white px-4 py-2 text-sm text-slate-900"
          >
            <option value="all">Semua Status</option>
            <option value="pending">Menunggu Persetujuan Admin</option>
            <option value="borrowed">Sedang Dipinjam</option>
            <option value="returned">Selesai Dikembalikan</option>
            <option value="rejected">Ditolak</option>
            <option value="cancelled">Dibatalkan</option>
          </select>
          <div class="flex gap-2">
            <BaseButton size="sm" variant="outline" @click="loadTracking(trackedPhone)">Muat Ulang</BaseButton>
            <BaseButton size="sm" variant="ghost" @click="resetTracking">Ganti Nomor</BaseButton>
          </div>
        </div>

        <div v-if="loadingBorrowings" class="mt-5 space-y-3">
          <div v-for="n in 2" :key="n" class="h-24 animate-pulse rounded-3xl bg-white" />
        </div>

        <EmptyState
          v-else-if="filteredBorrowings.length === 0"
          class="mt-5"
          title="Tidak ada pengajuan untuk nomor ini"
          description=""
        />

      <div v-else class="mt-5 space-y-3">
        <div
          v-for="b in filteredBorrowings"
          :key="b.id"
          class="flex flex-col justify-between gap-4 rounded-3xl border-l-4 border-emerald-500 bg-white p-5 shadow-sm sm:flex-row sm:items-center"
        >
          <div class="space-y-1.5">
            <div class="flex flex-wrap items-center gap-2">
              <span class="text-xs font-semibold text-slate-400">#{{ b.id }}</span>
              <StatusBadge :variant="borrowingStatusMeta(b.status).variant">
                {{ borrowingStatusMeta(b.status).label }}
              </StatusBadge>
              <span class="rounded-full bg-sage-100 px-2.5 py-0.5 text-xs font-medium text-emerald-800">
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

            <p v-if="b.status === 'cancelled'" class="text-xs text-slate-500">
              Dibatalkan otomatis karena belum sempat diproses admin. Silakan ajukan lagi jika masih perlu.
            </p>

            <p v-if="b.borrow_type === 'penyewaan'" class="text-xs font-medium text-emerald-700">
              Biaya sewa: {{ formatCurrency(b.rental_total_price) }}
            </p>
          </div>

          <div class="flex shrink-0 items-center gap-2">
            <BaseButton v-if="canRequestReturn(b)" size="sm" variant="outline" @click="openReturnModal(b)">
              <RotateCcw class="h-4 w-4" />
              <span>Ajukan Pengembalian</span>
            </BaseButton>
          </div>
        </div>
      </div>
      </template>
    </section>

    <!-- ================= FOOTER ================= -->
    <!-- Nama tim & logo afiliasi dipindah ke halaman login (kartu "Powered by"). -->
    <footer class="bg-emerald-900 py-6 text-center text-xs text-emerald-200/80">
      <p>© {{ new Date().getFullYear() }} Desa Campaka Mulya</p>
      <!-- Wajib untuk foto contoh berlisensi CC BY; hilang otomatis jika semua barang punya foto sendiri. -->
      <p v-if="photoCredits.length" class="mt-1 px-5 text-[11px] text-emerald-200/50">
        Foto contoh barang: {{ photoCredits.join(', ') }}
      </p>
    </footer>

    <BorrowRequestModal
      :open="borrowModalOpen"
      :items="items"
      :initial-item="selectedItemForBorrow"
      :public-config="publicConfig"
      @close="borrowModalOpen = false"
      @submitted="onBorrowSubmitted"
    />

    <ReturnRequestModal
      :open="returnModalOpen"
      :borrowing="selectedBorrowingForReturn"
      :verify-phone="trackedPhone"
      :items="items"
      @close="returnModalOpen = false"
      @submitted="onReturnSubmitted"
    />
  </div>
</template>
