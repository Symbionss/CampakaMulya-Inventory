<script setup>
import { computed, ref, watch } from 'vue'
import { Upload } from 'lucide-vue-next'
import BaseModal from '@/components/ui/BaseModal.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseInput from '@/components/ui/BaseInput.vue'
import api from '@/services/api'
import { useToastStore } from '@/stores/toast'

const props = defineProps({
  open: Boolean,
  borrowing: {
    type: Object,
    default: null,
  },
  items: {
    type: Array,
    default: () => [],
  },
  // Nomor HP pemohon (dari Cek Status) sebagai bukti kepemilikan pengajuan.
  verifyPhone: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['close', 'submitted'])
const toast = useToastStore()

const submitting = ref(false)
// Terisi jika nomor HP + barang tidak cocok dengan peminjaman aktif mana pun.
const matchProblem = ref(null)
const photoFile = ref(null)
const photoPreviewUrl = ref('')

const form = ref({
  item_id: '',
  borrow_type: 'peminjaman',
  returner_name: '',
  returner_phone: '',
  condition_on_return: 'Baik',
  return_notes: '',
})

const isLinkedBorrowing = computed(() => Boolean(props.borrowing))

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return
    matchProblem.value = null
    photoFile.value = null
    photoPreviewUrl.value = ''
    form.value = {
      item_id: props.items[0] ? String(props.items[0].id) : '',
      borrow_type: props.borrowing?.borrow_type || 'peminjaman',
      returner_name: props.borrowing?.borrower_name || '',
      returner_phone: props.verifyPhone,
      condition_on_return: 'Baik',
      return_notes: '',
    }
  }
)

watch(
  () => [form.value.item_id, form.value.returner_phone],
  () => {
    matchProblem.value = null
  }
)

// Cari peminjaman aktif milik nomor HP ini supaya status di Cek Status ikut berubah.
async function findActiveBorrowing(phone, itemId) {
  if (phone.replace(/\D/g, '').length < 9) return { borrowing: null, alreadyRequested: false }
  const { data } = await api.get('/borrowings', { params: { phone, limit: 100 } })
  const active = (data.data || []).filter(
    (b) => String(b.item_id) === String(itemId) && ['borrowed', 'approved'].includes(b.status),
  )
  // Daftar dari server terbaru dulu; yang paling lama dipinjam dikembalikan lebih dulu.
  const returnable = active.filter((b) => !['pending', 'verified'].includes(b.return_request_status))
  return { borrowing: returnable.at(-1) || null, alreadyRequested: active.length > 0 }
}

function handlePhotoChange(e) {
  const file = e.target.files?.[0]
  if (!file) return
  photoFile.value = file
  photoPreviewUrl.value = URL.createObjectURL(file)
}

async function handleSubmit({ allowUnlinked = false } = {}) {
  if (!isLinkedBorrowing.value) {
    if (!form.value.item_id) {
      toast.error('Silakan pilih barang yang akan dikembalikan.')
      return
    }
    if (!form.value.returner_name.trim() || !form.value.returner_phone.trim()) {
      toast.error('Nama dan nomor HP pengembali wajib diisi.')
      return
    }
  }

  submitting.value = true
  try {
    const phone = isLinkedBorrowing.value ? props.verifyPhone : form.value.returner_phone.trim()
    let target = props.borrowing
    if (!target && !allowUnlinked) {
      const match = await findActiveBorrowing(phone, form.value.item_id)
      if (!match.borrowing) {
        matchProblem.value = match.alreadyRequested ? 'already-requested' : 'not-found'
        return
      }
      target = match.borrowing
    }

    const fd = new FormData()
    fd.append('condition_on_return', form.value.condition_on_return)
    fd.append('return_notes', form.value.return_notes.trim())
    if (photoFile.value) {
      fd.append('return_photo', photoFile.value)
    }

    if (target) {
      fd.append('borrower_phone', phone)
      await api.post(`/borrowings/${target.id}/request-return`, fd)
    } else {
      fd.append('item_id', form.value.item_id)
      fd.append('borrow_type', form.value.borrow_type)
      fd.append('returner_name', form.value.returner_name.trim())
      fd.append('returner_phone', phone)
      await api.post('/returns-public', fd)
    }

    toast.success('Pengajuan pengembalian berhasil dikirim. Petugas akan memverifikasi barang Anda.')
    emit('submitted', target ? phone : '')
    emit('close')
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal mengirim pengajuan pengembalian.')
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <BaseModal
    :open="open"
    title="Ajukan Pengembalian Barang"
    :subtitle="isLinkedBorrowing ? `Pengembalian untuk ${borrowing.item_name} (${borrowing.quantity} unit)` : 'Isi data barang yang ingin dikembalikan'"
    max-width="max-w-lg"
    @close="emit('close')"
  >
    <form class="space-y-4" @submit.prevent="handleSubmit()">
      <div v-if="isLinkedBorrowing" class="rounded-xl border border-slate-200 bg-slate-50 p-3.5 text-sm">
        <p class="font-semibold text-slate-900">{{ borrowing.item_name }}</p>
        <p class="mt-0.5 text-xs text-slate-600">
          Peminjam: {{ borrowing.borrower_name }} • Jumlah: {{ borrowing.quantity }} unit
        </p>
      </div>

      <template v-else>
        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">
            Barang yang Dikembalikan <span class="text-red-500">*</span>
          </label>
          <select
            v-model="form.item_id"
            class="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900"
          >
            <option value="" disabled>Pilih barang...</option>
            <option v-for="it in items" :key="it.id" :value="String(it.id)">
              {{ it.name }} ({{ it.code }})
            </option>
          </select>
        </div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <BaseInput
            v-model="form.returner_name"
            label="Nama Pengembali"
            required
            placeholder="Contoh: Budi Santoso"
          />
          <BaseInput
            v-model="form.returner_phone"
            label="Nomor HP / WhatsApp"
            required
            placeholder="Contoh: 081234567890"
          />
        </div>
      </template>

      <div>
        <label class="mb-1.5 block text-sm font-medium text-slate-700">Kondisi Barang Saat Ini</label>
        <div class="grid grid-cols-3 gap-2">
          <button
            v-for="cond in ['Baik', 'Rusak Ringan', 'Rusak Berat']"
            :key="cond"
            type="button"
            class="rounded-xl border px-3 py-2 text-xs font-semibold transition sm:text-sm"
            :class="form.condition_on_return === cond
              ? 'border-emerald-600 bg-emerald-50 text-emerald-800'
              : 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50'"
            @click="form.condition_on_return = cond"
          >
            {{ cond }}
          </button>
        </div>
      </div>

      <div>
        <label class="mb-1.5 block text-sm font-medium text-slate-700">Catatan Pengembalian</label>
        <textarea
          v-model="form.return_notes"
          rows="2"
          placeholder="Contoh: Barang lengkap dan sudah dibersihkan"
          class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm text-slate-900 placeholder:text-slate-400"
        />
      </div>

      <div>
        <label class="mb-1.5 block text-sm font-medium text-slate-700">Foto Kondisi Barang (Disarankan)</label>
        <label class="flex cursor-pointer flex-col items-center justify-center rounded-xl border border-dashed border-slate-300 bg-white px-4 py-4 text-center hover:bg-slate-50">
          <Upload class="h-5 w-5 text-slate-400" />
          <span class="mt-1.5 text-sm font-medium text-slate-700">
            {{ photoFile ? photoFile.name : 'Ambil atau pilih foto barang' }}
          </span>
          <input type="file" accept=".jpg,.jpeg,.png,.webp" class="hidden" @change="handlePhotoChange" />
        </label>
        <img
          v-if="photoPreviewUrl"
          :src="photoPreviewUrl"
          alt="Preview kondisi barang"
          class="mt-3 h-36 w-full rounded-xl border border-slate-200 bg-slate-50 object-contain"
        />
      </div>

      <div
        v-if="matchProblem"
        role="alert"
        class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700"
      >
        <p v-if="matchProblem === 'already-requested'">
          Pengembalian barang ini sudah diajukan dan sedang menunggu dicek admin.
        </p>
        <template v-else>
          <p>
            Tidak ada peminjaman aktif untuk barang ini dengan nomor HP tersebut. Periksa lagi barangnya dan
            pakai nomor HP yang sama seperti saat mengajukan.
          </p>
          <button
            type="button"
            class="mt-1.5 font-semibold underline disabled:opacity-55"
            :disabled="submitting"
            @click="handleSubmit({ allowUnlinked: true })"
          >
            Saya meminjam tanpa lewat web, tetap kirim
          </button>
        </template>
      </div>

      <div class="flex flex-col-reverse gap-2 pt-2 sm:flex-row sm:justify-end">
        <BaseButton variant="outline" :disabled="submitting" @click="emit('close')">Batal</BaseButton>
        <BaseButton type="submit" :loading="submitting">Kirim Pengajuan Pengembalian</BaseButton>
      </div>
    </form>
  </BaseModal>
</template>
