<script setup>
import { computed, onMounted, ref } from 'vue'
import { AlertTriangle, Check, X, RotateCcw, EyeOff, Image as ImageIcon, Search } from 'lucide-vue-next'
import api from '@/services/api'
import { useToastStore } from '@/stores/toast'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseModal from '@/components/ui/BaseModal.vue'
import BaseInput from '@/components/ui/BaseInput.vue'
import StatusBadge from '@/components/ui/StatusBadge.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import {
  borrowingStatusMeta,
  borrowTypeLabel,
  formatCurrency,
  formatDate,
  formatDateTime,
  returnStatusMeta,
} from '@/utils/format'

const toast = useToastStore()

const activeTab = ref('borrowings')
const loading = ref(true)
const borrowings = ref([])
const publicReturns = ref([])

const search = ref('')
const statusFilter = ref('all')

const previewImage = ref({ open: false, title: '', url: '' })
const rejectModal = ref({ open: false, borrowing: null, notes: '', loading: false })
const verifyModal = ref({
  open: false,
  mode: 'borrowing', // 'borrowing' | 'public_return'
  record: null,
  approved: true,
  condition: 'Baik',
  notes: '',
  quantity: 1,
  loading: false,
})

const filteredBorrowings = computed(() => {
  const q = search.value.trim().toLowerCase()
  return borrowings.value.filter((b) => {
    const matchSearch =
      !q ||
      b.borrower_name.toLowerCase().includes(q) ||
      b.item_name.toLowerCase().includes(q) ||
      b.borrower_phone.toLowerCase().includes(q)
    const matchStatus = statusFilter.value === 'all' || b.status === statusFilter.value
    return matchSearch && matchStatus
  })
})

const filteredReturns = computed(() => {
  const q = search.value.trim().toLowerCase()
  return publicReturns.value.filter((pr) => {
    const matchSearch =
      !q ||
      pr.returner_name.toLowerCase().includes(q) ||
      pr.item_name.toLowerCase().includes(q) ||
      pr.returner_phone.toLowerCase().includes(q)
    const matchStatus = statusFilter.value === 'all' || pr.status === statusFilter.value
    return matchSearch && matchStatus
  })
})

function normalizePhone(raw) {
  const digits = String(raw || '').replace(/\D/g, '')
  if (digits.startsWith('62')) return `0${digits.slice(2)}`
  return digits.startsWith('8') ? `0${digits}` : digits
}

// Peringatan untuk pengembalian yang tidak tersambung ke pengajuan mana pun. Nama ikut
// dicocokkan karena nomor HP bisa salah ketik.
function unlinkedReturnWarning(pr) {
  if (pr.borrowing_id || pr.status !== 'pending') return ''
  const name = (pr.returner_name || '').trim().toLowerCase()
  const active = borrowings.value.find(
    (b) =>
      b.item_id === pr.item_id &&
      ['approved', 'borrowed'].includes(b.status) &&
      (normalizePhone(b.borrower_phone) === normalizePhone(pr.returner_phone) ||
        b.borrower_name.trim().toLowerCase() === name),
  )
  return active
    ? `Cocok dengan peminjaman aktif #${active.id}. Tolak yang ini, lalu verifikasi lewat pengajuan #${active.id}.`
    : 'Tidak tersambung ke peminjaman mana pun. Pastikan barangnya belum pernah dikembalikan.'
}

async function loadData() {
  loading.value = true
  try {
    const [bRes, rRes] = await Promise.all([
      api.get('/borrowings', { params: { include_hidden: 'true', limit: 200 } }),
      api.get('/returns-public', { params: { limit: 200 } }),
    ])
    borrowings.value = bRes.data.data || []
    publicReturns.value = rRes.data.data || []
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal memuat data peminjaman dan pengembalian.')
  } finally {
    loading.value = false
  }
}

onMounted(loadData)

async function approveBorrowing(b) {
  try {
    await api.patch(`/borrowings/${b.id}/approve`, {})
    toast.success(`Pengajuan #${b.id} disetujui dan stok barang telah dikurangi.`)
    await loadData()
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal menyetujui pengajuan.')
  }
}

function openRejectModal(b) {
  rejectModal.value = { open: true, borrowing: b, notes: '', loading: false }
}

async function submitReject() {
  const b = rejectModal.value.borrowing
  if (!b) return
  rejectModal.value.loading = true
  try {
    await api.patch(`/borrowings/${b.id}/reject`, { notes: rejectModal.value.notes.trim() })
    toast.success(`Pengajuan #${b.id} telah ditolak.`)
    rejectModal.value.open = false
    await loadData()
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal menolak pengajuan.')
  } finally {
    rejectModal.value.loading = false
  }
}

async function hideFromTracking(b) {
  try {
    await api.patch(`/borrowings/${b.id}/hide-from-tracking`)
    toast.success(`Pengajuan #${b.id} disembunyikan dari daftar tracking publik.`)
    await loadData()
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal menyembunyikan data.')
  }
}

function openVerifyBorrowing(b, approved = true) {
  verifyModal.value = {
    open: true,
    mode: 'borrowing',
    record: b,
    approved,
    condition: b.condition_on_return || 'Baik',
    notes: b.return_notes || '',
    quantity: b.quantity || 1,
    loading: false,
  }
}

function openVerifyPublicReturn(pr, approved = true) {
  verifyModal.value = {
    open: true,
    mode: 'public_return',
    record: pr,
    approved,
    condition: pr.condition_on_return || 'Baik',
    notes: pr.return_notes || '',
    quantity: 1,
    loading: false,
  }
}

async function submitVerify() {
  const vm = verifyModal.value
  if (!vm.record) return
  vm.loading = true
  try {
    if (vm.mode === 'borrowing') {
      await api.post(`/borrowings/${vm.record.id}/verify-return`, {
        approved: vm.approved,
        condition_on_return: vm.condition,
        return_notes: vm.notes.trim(),
      })
    } else {
      await api.post(`/returns-public/${vm.record.id}/verify`, {
        approved: vm.approved,
        condition_on_return: vm.condition,
        return_notes: vm.notes.trim(),
        quantity: Number(vm.quantity || 1),
      })
    }
    toast.success(vm.approved ? 'Pengembalian berhasil diverifikasi dan stok diperbarui.' : 'Pengajuan pengembalian ditolak.')
    vm.open = false
    await loadData()
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal memverifikasi pengembalian.')
  } finally {
    vm.loading = false
  }
}

function openPreview(title, url) {
  previewImage.value = { open: true, title, url }
}
</script>

<template>
  <div class="space-y-5">
    <!-- Tabs & Filters -->
    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div class="inline-flex rounded-xl border border-slate-200 bg-white p-1">
        <button
          type="button"
          class="rounded-lg px-4 py-2 text-sm font-semibold transition"
          :class="activeTab === 'borrowings' ? 'bg-emerald-600 text-white' : 'text-slate-600 hover:text-slate-900'"
          @click="activeTab = 'borrowings'; statusFilter = 'all'"
        >
          Peminjaman &amp; Sewa ({{ borrowings.length }})
        </button>
        <button
          type="button"
          class="rounded-lg px-4 py-2 text-sm font-semibold transition"
          :class="activeTab === 'returns' ? 'bg-emerald-600 text-white' : 'text-slate-600 hover:text-slate-900'"
          @click="activeTab = 'returns'; statusFilter = 'all'"
        >
          Pengembalian Publik ({{ publicReturns.length }})
        </button>
      </div>

      <div class="flex flex-col gap-2 sm:flex-row">
        <div class="relative">
          <Search class="pointer-events-none absolute left-3.5 top-3 h-4 w-4 text-slate-400" />
          <input
            v-model="search"
            type="text"
            placeholder="Cari nama, HP, atau barang..."
            class="w-full rounded-xl border border-slate-300 bg-white py-2.5 pl-10 pr-4 text-sm text-slate-900 sm:w-64"
          />
        </div>
        <select
          v-model="statusFilter"
          class="rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900"
        >
          <option value="all">Semua Status</option>
          <template v-if="activeTab === 'borrowings'">
            <option value="pending">Menunggu</option>
            <option value="borrowed">Sedang Dipinjam</option>
            <option value="returned">Selesai</option>
            <option value="rejected">Ditolak</option>
            <option value="cancelled">Dibatalkan</option>
          </template>
          <template v-else>
            <option value="pending">Menunggu Verifikasi</option>
            <option value="verified">Disetujui</option>
            <option value="rejected">Ditolak</option>
          </template>
        </select>
      </div>
    </div>

    <div v-if="loading" class="h-48 animate-pulse rounded-2xl border border-slate-200 bg-white" />

    <!-- Tab 1: Peminjaman & Sewa -->
    <template v-else-if="activeTab === 'borrowings'">
      <EmptyState
        v-if="filteredBorrowings.length === 0"
        title="Tidak ada data peminjaman"
      />

      <div v-else class="space-y-3">
        <div
          v-for="b in filteredBorrowings"
          :key="b.id"
          class="rounded-2xl border border-slate-200 bg-white p-4 shadow-sm"
        >
          <div class="flex flex-col justify-between gap-4 lg:flex-row lg:items-start">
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
                <span v-if="b.hidden_from_tracking_at" class="rounded-md bg-slate-200 px-2 py-0.5 text-[11px] font-medium text-slate-700">
                  Disembunyikan dari Publik
                </span>
              </div>

              <h3 class="text-base font-bold text-slate-900">
                {{ b.item_name }} — {{ b.quantity }} unit
              </h3>
              <p class="text-sm text-slate-700">
                <strong>{{ b.borrower_name }}</strong> ({{ b.borrower_phone }})
                <span v-if="b.borrower_address" class="text-slate-500">• {{ b.borrower_address }}</span>
              </p>
              <p class="text-xs text-slate-500">
                Diajukan: {{ formatDateTime(b.submitted_at) }} • Jadwal: {{ formatDate(b.borrow_date || b.requested_borrow_date) }} s.d. {{ formatDate(b.expected_return) }}
              </p>
              <p v-if="b.notes" class="whitespace-pre-line text-xs text-slate-600">Catatan: {{ b.notes }}</p>
              <p v-if="b.borrow_type === 'penyewaan'" class="text-xs font-semibold text-emerald-700">
                Total Sewa: {{ formatCurrency(b.rental_total_price) }} (Pembayaran: {{ b.payment_status }})
              </p>
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <BaseButton
                v-if="b.payment_proof_url"
                size="sm"
                variant="outline"
                @click="openPreview(`Bukti Bayar #${b.id}`, b.payment_proof_url)"
              >
                <ImageIcon class="h-4 w-4" />
                <span>Bukti Bayar</span>
              </BaseButton>

              <BaseButton
                v-if="b.return_photo_url"
                size="sm"
                variant="outline"
                @click="openPreview(`Foto Kondisi Kembali #${b.id}`, b.return_photo_url)"
              >
                <ImageIcon class="h-4 w-4" />
                <span>Foto Kembali</span>
              </BaseButton>

              <template v-if="b.status === 'pending'">
                <BaseButton size="sm" @click="approveBorrowing(b)">
                  <Check class="h-4 w-4" />
                  <span>Setujui</span>
                </BaseButton>
                <BaseButton size="sm" variant="danger" @click="openRejectModal(b)">
                  <X class="h-4 w-4" />
                  <span>Tolak</span>
                </BaseButton>
              </template>

              <BaseButton
                v-if="b.status === 'borrowed' || b.status === 'approved'"
                size="sm"
                @click="openVerifyBorrowing(b, true)"
              >
                <RotateCcw class="h-4 w-4" />
                <span>Verifikasi Kembali</span>
              </BaseButton>

              <BaseButton
                v-if="!b.hidden_from_tracking_at"
                size="sm"
                variant="ghost"
                title="Sembunyikan dari portal cek status publik"
                @click="hideFromTracking(b)"
              >
                <EyeOff class="h-4 w-4" />
                <span>Sembunyikan</span>
              </BaseButton>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- Tab 2: Pengembalian Publik -->
    <template v-else>
      <EmptyState
        v-if="filteredReturns.length === 0"
        title="Belum ada pengajuan pengembalian publik"
      />

      <div v-else class="space-y-3">
        <div
          v-for="pr in filteredReturns"
          :key="pr.id"
          class="rounded-2xl border border-slate-200 bg-white p-4 shadow-sm"
        >
          <div class="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
            <div class="space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-xs font-semibold text-slate-400">RET #{{ pr.id }}</span>
                <StatusBadge :variant="returnStatusMeta(pr.status).variant">
                  {{ returnStatusMeta(pr.status).label }}
                </StatusBadge>
                <span class="rounded-md bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-600">
                  {{ pr.borrowing_id ? `Terkait Pengajuan #${pr.borrowing_id}` : 'Pengembalian Mandiri' }}
                </span>
              </div>
              <h3 class="text-base font-bold text-slate-900">{{ pr.item_name }}</h3>
              <p class="text-sm text-slate-700">
                Pengembali: <strong>{{ pr.returner_name }}</strong> ({{ pr.returner_phone }}) • Kondisi: <strong>{{ pr.condition_on_return }}</strong>
              </p>
              <p class="text-xs text-slate-500">Dikirim: {{ formatDateTime(pr.submitted_at) }}</p>
              <p v-if="pr.return_notes" class="text-xs text-slate-600">Catatan: {{ pr.return_notes }}</p>
              <p
                v-if="unlinkedReturnWarning(pr)"
                class="flex items-start gap-1.5 rounded-xl border border-amber-200 bg-amber-50 px-3 py-2 text-xs font-medium text-amber-800"
              >
                <AlertTriangle class="mt-px h-3.5 w-3.5 shrink-0" />
                <span>{{ unlinkedReturnWarning(pr) }}</span>
              </p>
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <BaseButton
                v-if="pr.return_photo_url"
                size="sm"
                variant="outline"
                @click="openPreview(`Foto Pengembalian #${pr.id}`, pr.return_photo_url)"
              >
                <ImageIcon class="h-4 w-4" />
                <span>Lihat Foto</span>
              </BaseButton>

              <template v-if="pr.status === 'pending'">
                <BaseButton size="sm" @click="openVerifyPublicReturn(pr, true)">
                  <Check class="h-4 w-4" />
                  <span>Terima</span>
                </BaseButton>
                <BaseButton size="sm" variant="danger" @click="openVerifyPublicReturn(pr, false)">
                  <X class="h-4 w-4" />
                  <span>Tolak</span>
                </BaseButton>
              </template>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- Modal Preview Foto -->
    <BaseModal :open="previewImage.open" :title="previewImage.title" max-width="max-w-lg" @close="previewImage.open = false">
      <img :src="previewImage.url" :alt="previewImage.title" class="max-h-[70vh] w-full rounded-xl object-contain bg-slate-50" />
    </BaseModal>

    <!-- Modal Tolak Pengajuan -->
    <BaseModal :open="rejectModal.open" title="Tolak Pengajuan" max-width="max-w-md" @close="rejectModal.open = false">
      <form class="space-y-4" @submit.prevent="submitReject">
        <p class="text-sm text-slate-600">
          Alasan penolakan untuk <strong>{{ rejectModal.borrowing?.borrower_name }}</strong>
        </p>
        <textarea
          v-model="rejectModal.notes"
          rows="3"
          placeholder="Contoh: Barang sedang dipakai kegiatan kantor desa."
          class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm text-slate-900"
        />
        <div class="flex justify-end gap-2">
          <BaseButton variant="outline" @click="rejectModal.open = false">Batal</BaseButton>
          <BaseButton type="submit" variant="danger" :loading="rejectModal.loading">Tolak Pengajuan</BaseButton>
        </div>
      </form>
    </BaseModal>

    <!-- Modal Verifikasi Pengembalian -->
    <BaseModal
      :open="verifyModal.open"
      :title="verifyModal.approved ? 'Verifikasi Pengembalian Barang' : 'Tolak Pengajuan Pengembalian'"
      max-width="max-w-md"
      @close="verifyModal.open = false"
    >
      <form class="space-y-4" @submit.prevent="submitVerify">
        <BaseInput
          v-if="verifyModal.mode === 'public_return' && !verifyModal.record?.borrowing_id && verifyModal.approved"
          v-model="verifyModal.quantity"
          type="number"
          min="1"
          label="Jumlah Barang Dikembalikan ke Stok"
          required
        />

        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Kondisi Barang</label>
          <select
            v-model="verifyModal.condition"
            class="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900"
          >
            <option value="Baik">Baik</option>
            <option value="Rusak Ringan">Rusak Ringan</option>
            <option value="Rusak Berat">Rusak Berat</option>
          </select>
        </div>

        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Catatan Verifikasi Petugas</label>
          <textarea
            v-model="verifyModal.notes"
            rows="2"
            placeholder="Catatan pengecekan barang..."
            class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm text-slate-900"
          />
        </div>

        <div class="flex justify-end gap-2 pt-2">
          <BaseButton variant="outline" @click="verifyModal.open = false">Batal</BaseButton>
          <BaseButton
            type="submit"
            :variant="verifyModal.approved ? 'primary' : 'danger'"
            :loading="verifyModal.loading"
          >
            {{ verifyModal.approved ? 'Verifikasi & Kembalikan Stok' : 'Tolak Pengembalian' }}
          </BaseButton>
        </div>
      </form>
    </BaseModal>
  </div>
</template>
