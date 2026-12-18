<script setup>
import { computed, ref, watch } from 'vue'
import { CheckCircle2, Minus, Plus, QrCode, Upload, MessageCircle } from 'lucide-vue-next'
import BaseModal from '@/components/ui/BaseModal.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseInput from '@/components/ui/BaseInput.vue'
import api from '@/services/api'
import { useToastStore } from '@/stores/toast'
import { formatCurrency, formatDate, todayISO } from '@/utils/format'

const props = defineProps({
  open: Boolean,
  items: {
    type: Array,
    default: () => [],
  },
  initialItem: {
    type: Object,
    default: null,
  },
  publicConfig: {
    type: Object,
    default: () => ({}),
  },
})

const emit = defineEmits(['close', 'submitted'])
const toast = useToastStore()

const step = ref(1)
const submitting = ref(false)
const submittedBorrowing = ref(null)

const form = ref({
  item_id: '',
  borrow_type: 'peminjaman',
  quantity: 1,
  requested_borrow_date: todayISO(),
  duration_days: 1,
  borrower_name: '',
  borrower_phone: '',
  borrower_address: '',
  notes: '',
})

const paymentFile = ref(null)
const paymentPreviewUrl = ref('')

const availableItems = computed(() => props.items.filter((it) => it.stock > 0))

const selectedItem = computed(() =>
  props.items.find((it) => String(it.id) === String(form.value.item_id)) || null
)

const isRental = computed(() => form.value.borrow_type === 'penyewaan')

const totalSteps = computed(() => (isRental.value ? 4 : 3))

const stepsMeta = computed(() => {
  if (isRental.value) {
    return [
      { id: 1, label: 'Barang' },
      { id: 2, label: 'Data Diri' },
      { id: 3, label: 'Bayar QRIS' },
      { id: 4, label: 'Konfirmasi' },
    ]
  }
  return [
    { id: 1, label: 'Barang' },
    { id: 2, label: 'Data Diri' },
    { id: 3, label: 'Konfirmasi' },
  ]
})

const estimatedReturnDate = computed(() => {
  if (!form.value.requested_borrow_date) return '-'
  const d = new Date(`${form.value.requested_borrow_date}T00:00:00`)
  if (Number.isNaN(d.getTime())) return '-'
  d.setDate(d.getDate() + Math.max(1, Number(form.value.duration_days || 1)))
  return formatDate(d.toISOString().slice(0, 10))
})

const estimatedTotalPrice = computed(() => {
  if (!isRental.value || !selectedItem.value) return 0
  return (
    Number(selectedItem.value.price || 0) *
    Math.max(1, Number(form.value.quantity || 1)) *
    Math.max(1, Number(form.value.duration_days || 1))
  )
})

function syncDefaultBorrowType(item) {
  if (!item) return
  if (item.service_mode === 'rent') {
    form.value.borrow_type = 'penyewaan'
  } else {
    form.value.borrow_type = 'peminjaman'
  }
  if (form.value.quantity > item.stock) {
    form.value.quantity = Math.max(1, item.stock)
  }
}

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return
    step.value = 1
    submittedBorrowing.value = null
    paymentFile.value = null
    paymentPreviewUrl.value = ''
    form.value = {
      item_id: props.initialItem ? String(props.initialItem.id) : '',
      borrow_type: 'peminjaman',
      quantity: 1,
      requested_borrow_date: todayISO(),
      duration_days: 1,
      borrower_name: '',
      borrower_phone: '',
      borrower_address: '',
      notes: '',
    }
    if (props.initialItem) {
      syncDefaultBorrowType(props.initialItem)
    } else if (availableItems.value.length > 0) {
      form.value.item_id = String(availableItems.value[0].id)
      syncDefaultBorrowType(availableItems.value[0])
    }
  }
)

watch(selectedItem, (item) => {
  if (item) {
    syncDefaultBorrowType(item)
  }
})

function handleFileChange(e) {
  const file = e.target.files?.[0]
  if (!file) return
  paymentFile.value = file
  paymentPreviewUrl.value = URL.createObjectURL(file)
}

function adjustQty(delta) {
  const maxStock = selectedItem.value?.stock || 1
  const next = Number(form.value.quantity || 1) + delta
  form.value.quantity = Math.min(maxStock, Math.max(1, next))
}

function validateStep() {
  if (step.value === 1) {
    if (!selectedItem.value) {
      toast.error('Silakan pilih barang terlebih dahulu.')
      return false
    }
    if (form.value.quantity < 1 || form.value.quantity > selectedItem.value.stock) {
      toast.error(`Jumlah harus antara 1 sampai ${selectedItem.value.stock} unit.`)
      return false
    }
    if (!form.value.requested_borrow_date) {
      toast.error('Silakan pilih tanggal mulai pinjam atau sewa.')
      return false
    }
    if (Number(form.value.duration_days) < 1) {
      toast.error('Lama pinjam/sewa minimal 1 hari.')
      return false
    }
  }
  if (step.value === 2) {
    if (!form.value.borrower_name.trim()) {
      toast.error('Silakan isi nama lengkap Anda.')
      return false
    }
    if (!form.value.borrower_phone.trim()) {
      toast.error('Silakan isi nomor HP atau WhatsApp yang aktif.')
      return false
    }
  }
  return true
}

function nextStep() {
  if (!validateStep()) return
  if (step.value < totalSteps.value) {
    step.value += 1
  }
}

function prevStep() {
  if (step.value > 1) {
    step.value -= 1
  }
}

async function submitBorrowing() {
  if (!selectedItem.value) return
  submitting.value = true
  try {
    const fd = new FormData()
    fd.append('borrow_type', form.value.borrow_type)
    fd.append('item_id', String(selectedItem.value.id))
    fd.append('borrower_name', form.value.borrower_name.trim())
    fd.append('borrower_phone', form.value.borrower_phone.trim())
    fd.append('borrower_address', form.value.borrower_address.trim())
    fd.append('quantity', String(form.value.quantity))
    fd.append('requested_borrow_date', form.value.requested_borrow_date)
    if (isRental.value) {
      fd.append('rental_duration_days', String(form.value.duration_days))
    } else {
      fd.append('duration_days', String(form.value.duration_days))
    }
    fd.append('notes', form.value.notes.trim())
    if (paymentFile.value) {
      fd.append('payment_proof', paymentFile.value)
    }

    const { data } = await api.post('/borrowings', fd)
    submittedBorrowing.value = data.data
    toast.success('Pengajuan Anda berhasil dikirim!')
    emit('submitted', data.data)
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal mengirim pengajuan. Periksa kembali isian Anda.')
  } finally {
    submitting.value = false
  }
}

const adminWhatsAppLink = computed(() => {
  const num = (props.publicConfig?.admin_whatsapp_number || '').replace(/\D/g, '')
  if (!num || !submittedBorrowing.value) return ''
  const text = encodeURIComponent(
    `Halo Admin Desa Campaka Mulya, saya ${submittedBorrowing.value.borrower_name} baru mengajukan ${
      submittedBorrowing.value.borrow_type === 'penyewaan' ? 'Sewa Barang' : 'Pinjam Gratis'
    } untuk ${submittedBorrowing.value.item_name} (${submittedBorrowing.value.quantity} unit).`
  )
  return `https://wa.me/${num}?text=${text}`
})
</script>

<template>
  <BaseModal
    :open="open"
    :title="submittedBorrowing ? 'Pengajuan Terkirim' : 'Formulir Pinjam / Sewa Barang'"
    :subtitle="submittedBorrowing ? 'Pantau status persetujuan pada daftar Cek Status' : 'Ikuti langkah singkat di bawah ini'"
    max-width="max-w-lg"
    @close="emit('close')"
  >
    <!-- Layar Sukses -->
    <div v-if="submittedBorrowing" class="space-y-4 py-2 text-center">
      <div class="mx-auto flex h-14 w-14 items-center justify-center rounded-full bg-emerald-100 text-emerald-600">
        <CheckCircle2 class="h-8 w-8" />
      </div>
      <div>
        <h4 class="text-lg font-semibold text-slate-900">Terima Kasih, {{ submittedBorrowing.borrower_name }}!</h4>
        <p class="mt-1 text-sm text-slate-600">
          Pengajuan untuk <strong>{{ submittedBorrowing.item_name }}</strong> ({{ submittedBorrowing.quantity }} unit)
          sedang <strong>Menunggu Persetujuan Admin</strong>.
        </p>
      </div>

      <div class="rounded-xl border border-slate-200 bg-slate-50 p-4 text-left text-sm">
        <div class="flex justify-between py-1">
          <span class="text-slate-500">Nomor Pengajuan</span>
          <span class="font-semibold text-slate-900">#{{ submittedBorrowing.id }}</span>
        </div>
        <div class="flex justify-between py-1">
          <span class="text-slate-500">Jenis Layanan</span>
          <span class="font-medium text-slate-900">
            {{ submittedBorrowing.borrow_type === 'penyewaan' ? 'Sewa Barang' : 'Pinjam Gratis' }}
          </span>
        </div>
        <div v-if="submittedBorrowing.borrow_type === 'penyewaan'" class="flex justify-between py-1">
          <span class="text-slate-500">Total Biaya Sewa</span>
          <span class="font-semibold text-emerald-700">{{ formatCurrency(submittedBorrowing.rental_total_price) }}</span>
        </div>
      </div>

      <div class="flex flex-col gap-2 pt-2">
        <a
          v-if="adminWhatsAppLink"
          :href="adminWhatsAppLink"
          target="_blank"
          rel="noopener"
          class="inline-flex w-full items-center justify-center gap-2 rounded-xl border border-emerald-600 bg-emerald-50 px-4 py-2.5 text-sm font-semibold text-emerald-700 hover:bg-emerald-100"
        >
          <MessageCircle class="h-4 w-4" />
          <span>Hubungi Admin via WhatsApp</span>
        </a>
        <BaseButton block @click="emit('close')">Selesai</BaseButton>
      </div>
    </div>

    <!-- Step Indicator -->
    <div v-else class="space-y-5">
      <div class="flex items-center justify-between gap-2 rounded-xl bg-slate-100 p-2">
        <div
          v-for="s in stepsMeta"
          :key="s.id"
          class="flex flex-1 items-center justify-center gap-1.5 rounded-lg px-2 py-1.5 text-xs font-medium transition"
          :class="step === s.id
            ? 'bg-white text-emerald-700 shadow-sm'
            : step > s.id
              ? 'text-emerald-700'
              : 'text-slate-500'"
        >
          <span
            class="flex h-5 w-5 shrink-0 items-center justify-center rounded-full text-[11px] font-bold"
            :class="step >= s.id ? 'bg-emerald-600 text-white' : 'bg-slate-300 text-slate-600'"
          >
            {{ s.id }}
          </span>
          <!-- Di HP hanya label langkah aktif yang tampil supaya tidak berdesakan. -->
          <span class="whitespace-nowrap" :class="step === s.id ? 'inline' : 'hidden sm:inline'">{{ s.label }}</span>
        </div>
      </div>

      <!-- Langkah 1: Pilih Barang & Layanan -->
      <div v-if="step === 1" class="space-y-4">
        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">
            Barang yang Diajukan <span class="text-red-500">*</span>
          </label>
          <select
            v-model="form.item_id"
            class="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900"
          >
            <option value="" disabled>Pilih barang tersedia...</option>
            <option v-for="it in availableItems" :key="it.id" :value="String(it.id)">
              {{ it.name }} (Tersedia {{ it.stock }} unit)
            </option>
          </select>
        </div>

        <!-- Barang yang hanya bisa dipinjam ATAU disewa: cukup tampilkan keterangannya. -->
        <div
          v-if="selectedItem && selectedItem.service_mode !== 'both'"
          class="flex items-center justify-between gap-3 rounded-xl bg-slate-50 px-3.5 py-2.5 text-sm"
        >
          <span class="text-slate-500">Jenis layanan</span>
          <span class="font-semibold text-slate-900">
            <template v-if="selectedItem.service_mode === 'rent'">
              Sewa · {{ formatCurrency(selectedItem.price) }} / hari
            </template>
            <template v-else>Pinjam gratis</template>
          </span>
        </div>

        <div v-else-if="selectedItem">
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Jenis Layanan</label>
          <div class="grid grid-cols-2 gap-2.5">
            <button
              v-if="selectedItem.service_mode === 'borrow' || selectedItem.service_mode === 'both'"
              type="button"
              class="rounded-xl border p-3 text-left transition"
              :class="form.borrow_type === 'peminjaman'
                ? 'border-emerald-600 bg-emerald-50 text-emerald-900'
                : 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50'"
              @click="form.borrow_type = 'peminjaman'"
            >
              <p class="text-sm font-semibold">Pinjam Gratis</p>
              <p class="mt-0.5 text-xs text-slate-500">Tanpa biaya sewa</p>
            </button>

            <button
              v-if="selectedItem.service_mode === 'rent' || selectedItem.service_mode === 'both'"
              type="button"
              class="rounded-xl border p-3 text-left transition"
              :class="form.borrow_type === 'penyewaan'
                ? 'border-emerald-600 bg-emerald-50 text-emerald-900'
                : 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50'"
              @click="form.borrow_type = 'penyewaan'"
            >
              <p class="text-sm font-semibold">Sewa Barang</p>
              <p class="mt-0.5 text-xs text-slate-500">{{ formatCurrency(selectedItem.price) }} / hari</p>
            </button>
          </div>
        </div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <label class="mb-1.5 block text-sm font-medium text-slate-700">Jumlah Unit</label>
            <div class="flex items-center gap-2">
              <button
                type="button"
                class="flex h-10 w-10 items-center justify-center rounded-xl border border-slate-300 bg-white text-slate-700 hover:bg-slate-50"
                @click="adjustQty(-1)"
              >
                <Minus class="h-4 w-4" />
              </button>
              <input
                v-model.number="form.quantity"
                type="number"
                min="1"
                :max="selectedItem?.stock || 1"
                class="h-10 w-full rounded-xl border border-slate-300 text-center text-sm font-semibold text-slate-900"
              />
              <button
                type="button"
                class="flex h-10 w-10 items-center justify-center rounded-xl border border-slate-300 bg-white text-slate-700 hover:bg-slate-50"
                @click="adjustQty(1)"
              >
                <Plus class="h-4 w-4" />
              </button>
            </div>
          </div>

          <BaseInput
            v-model="form.duration_days"
            type="number"
            min="1"
            label="Lama Pinjam / Sewa (Hari)"
            required
            placeholder="Contoh: 2"
          />
        </div>

        <BaseInput
          v-model="form.requested_borrow_date"
          type="date"
          label="Tanggal Mulai Dipakai"
          required
          :hint="`Perkiraan tanggal kembali: ${estimatedReturnDate}`"
        />

        <div v-if="isRental && selectedItem" class="rounded-xl border border-emerald-200 bg-emerald-50 p-3.5 text-sm text-emerald-900">
          <div class="flex items-center justify-between">
            <span>Perkiraan Total Biaya Sewa</span>
            <span class="text-base font-bold">{{ formatCurrency(estimatedTotalPrice) }}</span>
          </div>
          <p class="mt-1 text-xs text-emerald-700">
            {{ form.quantity }} unit × {{ form.duration_days }} hari × {{ formatCurrency(selectedItem.price) }}
          </p>
        </div>
      </div>

      <!-- Langkah 2: Data Peminjam -->
      <div v-if="step === 2" class="space-y-4">
        <BaseInput
          v-model="form.borrower_name"
          label="Nama Lengkap"
          required
          placeholder="Contoh: Budi Santoso"
        />
        <BaseInput
          v-model="form.borrower_phone"
          label="Nomor HP / WhatsApp Aktif"
          required
          placeholder="Contoh: 081234567890"
          hint="Nomor ini digunakan petugas desa untuk menghubungi Anda."
        />
        <BaseInput
          v-model="form.borrower_address"
          label="Alamat (Dusun / RT / RW)"
          placeholder="Contoh: Dusun Krajan RT 02 / RW 01"
        />
        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Keperluan / Catatan</label>
          <textarea
            v-model="form.notes"
            rows="2"
            placeholder="Contoh: Untuk acara kerja bakti atau hajatan warga"
            class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm text-slate-900 placeholder:text-slate-400"
          />
        </div>
      </div>

      <!-- Langkah 3 (Khusus Sewa): Pembayaran QRIS -->
      <div v-if="isRental && step === 3" class="space-y-4">
        <div class="rounded-xl border border-slate-200 bg-slate-50 p-4 text-center">
          <p class="text-xs font-medium uppercase tracking-wide text-slate-500">Total Pembayaran Sewa</p>
          <p class="mt-1 text-2xl font-bold text-emerald-700">{{ formatCurrency(estimatedTotalPrice) }}</p>

          <div v-if="publicConfig?.rental_qris_image_url" class="mt-4">
            <img
              :src="publicConfig.rental_qris_image_url"
              alt="QRIS Pembayaran Desa Campaka Mulya"
              class="mx-auto h-52 w-52 rounded-xl border border-slate-200 bg-white object-contain p-2"
            />
          </div>
          <div v-else class="mx-auto mt-4 flex max-w-xs flex-col items-center rounded-xl border border-dashed border-slate-300 bg-white p-4 text-xs text-slate-500">
            <QrCode class="mb-2 h-8 w-8 text-slate-400" />
            <span>Gambar QRIS belum diunggah admin. Anda dapat membayar langsung ke petugas desa saat mengambil barang.</span>
          </div>

          <a
            v-if="publicConfig?.rental_qris_link"
            :href="publicConfig.rental_qris_link"
            target="_blank"
            rel="noopener"
            class="mt-3 inline-block text-xs font-semibold text-emerald-700 underline"
          >
            Buka Tautan Pembayaran QRIS
          </a>
        </div>

        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">
            Upload Bukti Pembayaran (Opsional)
          </label>
          <label class="flex cursor-pointer flex-col items-center justify-center rounded-xl border border-dashed border-slate-300 bg-white px-4 py-5 text-center transition hover:bg-slate-50">
            <Upload class="h-6 w-6 text-slate-400" />
            <span class="mt-2 text-sm font-medium text-slate-700">
              {{ paymentFile ? paymentFile.name : 'Pilih foto bukti transfer / QRIS' }}
            </span>
            <span class="mt-0.5 text-xs text-slate-500">Format JPG, PNG, atau WEBP</span>
            <input type="file" accept=".jpg,.jpeg,.png,.webp" class="hidden" @change="handleFileChange" />
          </label>
          <img
            v-if="paymentPreviewUrl"
            :src="paymentPreviewUrl"
            alt="Preview bukti pembayaran"
            class="mt-3 h-36 w-full rounded-xl border border-slate-200 object-contain bg-slate-50"
          />
        </div>
      </div>

      <!-- Langkah Terakhir: Konfirmasi -->
      <div v-if="step === totalSteps" class="space-y-4">
        <div class="rounded-xl border border-slate-200 bg-slate-50 p-4 text-sm">
          <h4 class="font-semibold text-slate-900">Ringkasan Pengajuan</h4>
          <dl class="mt-3 space-y-2">
            <div class="flex justify-between gap-2">
              <dt class="text-slate-500">Barang</dt>
              <dd class="text-right font-medium text-slate-900">{{ selectedItem?.name }} ({{ form.quantity }} unit)</dd>
            </div>
            <div class="flex justify-between gap-2">
              <dt class="text-slate-500">Layanan</dt>
              <dd class="font-medium text-slate-900">{{ isRental ? 'Sewa Barang' : 'Pinjam Gratis' }}</dd>
            </div>
            <div class="flex justify-between gap-2">
              <dt class="text-slate-500">Jadwal Pakai</dt>
              <dd class="text-right font-medium text-slate-900">
                {{ formatDate(form.requested_borrow_date) }} ({{ form.duration_days }} hari)
              </dd>
            </div>
            <div class="flex justify-between gap-2">
              <dt class="text-slate-500">Pemohon</dt>
              <dd class="text-right font-medium text-slate-900">{{ form.borrower_name }} ({{ form.borrower_phone }})</dd>
            </div>
            <div v-if="isRental" class="flex justify-between gap-2 border-t border-slate-200 pt-2">
              <dt class="font-medium text-slate-700">Total Biaya Sewa</dt>
              <dd class="font-bold text-emerald-700">{{ formatCurrency(estimatedTotalPrice) }}</dd>
            </div>
          </dl>
        </div>
        <p class="text-xs text-slate-500">
          Setelah dikirim, admin desa akan memeriksa ketersediaan barang dan menyetujui pengajuan Anda.
        </p>
      </div>
    </div>

    <template v-if="!submittedBorrowing" #footer>
      <div class="flex items-center justify-between gap-2">
        <BaseButton v-if="step > 1" variant="outline" :disabled="submitting" @click="prevStep">
          Sebelumnya
        </BaseButton>
        <div v-else />

        <BaseButton v-if="step < totalSteps" @click="nextStep">
          Lanjut
        </BaseButton>
        <BaseButton v-else :loading="submitting" @click="submitBorrowing">
          Kirim Pengajuan
        </BaseButton>
      </div>
    </template>
  </BaseModal>
</template>
