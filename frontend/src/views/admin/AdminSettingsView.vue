<script setup>
import { onMounted, ref } from 'vue'
import { Upload, QrCode, MessageCircle } from 'lucide-vue-next'
import api from '@/services/api'
import { useToastStore } from '@/stores/toast'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseInput from '@/components/ui/BaseInput.vue'
import StatusBadge from '@/components/ui/StatusBadge.vue'

const toast = useToastStore()

const loading = ref(true)
const saving = ref(false)
const tokenConfigured = ref(false)

const qrisFile = ref(null)
const qrisPreviewUrl = ref('')

const form = ref({
  rental_qris_link: '',
  admin_whatsapp_number: '',
  whatsapp_api_url: '',
  whatsapp_api_token: '',
  whatsapp_message_template: '',
})

const placeholders = ['{borrow_type}', '{borrower_name}', '{borrower_phone}', '{item_name}', '{quantity}', '{status}']

async function loadSettings() {
  loading.value = true
  try {
    const { data } = await api.get('/admin/public-config')
    const cfg = data.data
    form.value.rental_qris_link = cfg.rental_qris_link || ''
    form.value.admin_whatsapp_number = cfg.admin_whatsapp_number || ''
    form.value.whatsapp_api_url = cfg.whatsapp_api_url || ''
    form.value.whatsapp_api_token = ''
    form.value.whatsapp_message_template = cfg.whatsapp_message_template || ''
    qrisPreviewUrl.value = cfg.rental_qris_image_url || ''
    tokenConfigured.value = Boolean(cfg.whatsapp_api_token_configured)
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal memuat pengaturan.')
  } finally {
    loading.value = false
  }
}

onMounted(loadSettings)

function handleQRISChange(e) {
  const file = e.target.files?.[0]
  if (!file) return
  qrisFile.value = file
  qrisPreviewUrl.value = URL.createObjectURL(file)
}

function insertPlaceholder(ph) {
  form.value.whatsapp_message_template = `${form.value.whatsapp_message_template} ${ph}`.trim()
}

async function saveSettings() {
  saving.value = true
  try {
    const fd = new FormData()
    fd.append('rental_qris_link', form.value.rental_qris_link.trim())
    fd.append('admin_whatsapp_number', form.value.admin_whatsapp_number.trim())
    fd.append('whatsapp_api_url', form.value.whatsapp_api_url.trim())
    if (form.value.whatsapp_api_token.trim()) {
      fd.append('whatsapp_api_token', form.value.whatsapp_api_token.trim())
    }
    fd.append('whatsapp_message_template', form.value.whatsapp_message_template.trim())
    if (qrisFile.value) {
      fd.append('rental_qris_image', qrisFile.value)
    }

    const { data } = await api.put('/public-config', fd)
    tokenConfigured.value = Boolean(data.data?.whatsapp_api_token_configured)
    form.value.whatsapp_api_token = ''
    qrisFile.value = null
    toast.success('Pengaturan QRIS dan WhatsApp berhasil disimpan.')
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal menyimpan pengaturan.')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div v-if="loading" class="h-64 animate-pulse rounded-2xl border border-slate-200 bg-white" />

  <form v-else class="mx-auto max-w-3xl space-y-6" @submit.prevent="saveSettings">
    <!-- Pengaturan QRIS -->
    <section class="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm">
      <div class="flex items-center gap-2.5">
        <QrCode class="h-5 w-5 text-emerald-600" />
        <div>
          <h2 class="text-base font-bold text-slate-900">Pembayaran QRIS Sewa Barang</h2>
          <p class="text-xs text-slate-500">Ditampilkan kepada warga saat menyewa barang desa.</p>
        </div>
      </div>

      <div class="mt-5 space-y-4">
        <BaseInput
          v-model="form.rental_qris_link"
          label="Tautan QRIS / Info Rekening (Opsional)"
          placeholder="Contoh: https://qris.example.com/desa-campakamulya"
        />

        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Gambar Kode QRIS</label>
          <label class="flex cursor-pointer items-center justify-center gap-2 rounded-xl border border-dashed border-slate-300 px-4 py-4 text-sm text-slate-600 hover:bg-slate-50">
            <Upload class="h-4 w-4" />
            <span>{{ qrisFile ? qrisFile.name : 'Unggah gambar QRIS baru (JPG/PNG/WEBP)' }}</span>
            <input type="file" accept=".jpg,.jpeg,.png,.webp" class="hidden" @change="handleQRISChange" />
          </label>
          <img
            v-if="qrisPreviewUrl"
            :src="qrisPreviewUrl"
            alt="Preview QRIS"
            class="mt-3 h-48 w-48 rounded-xl border border-slate-200 bg-white object-contain p-2"
          />
        </div>
      </div>
    </section>

    <!-- Pengaturan Gateway WhatsApp -->
    <section class="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm">
      <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div class="flex items-center gap-2.5">
          <MessageCircle class="h-5 w-5 text-emerald-600" />
          <div>
            <h2 class="text-base font-bold text-slate-900">Notifikasi WhatsApp Admin</h2>
            <p class="text-xs text-slate-500">Kirim pemberitahuan otomatis saat warga mengajukan peminjaman/sewa.</p>
          </div>
        </div>

        <StatusBadge :variant="tokenConfigured ? 'success' : 'neutral'">
          {{ tokenConfigured ? 'Token API Terpasang' : 'Token Belum Diatur' }}
        </StatusBadge>
      </div>

      <div class="mt-5 space-y-4">
        <BaseInput
          v-model="form.admin_whatsapp_number"
          label="Nomor WhatsApp Admin"
          placeholder="Contoh: 6281234567890"
          hint="Gunakan kode negara 62 tanpa tanda + atau spasi."
        />

        <BaseInput
          v-model="form.whatsapp_api_url"
          label="URL Gateway API WhatsApp"
          placeholder="Contoh: https://api.fonnte.com/send"
        />

        <BaseInput
          v-model="form.whatsapp_api_token"
          type="password"
          label="Token API WhatsApp"
          :placeholder="tokenConfigured ? 'Biarkan kosong jika tidak ingin mengganti token' : 'Masukkan token API gateway'"
        />

        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Template Pesan Notifikasi</label>
          <textarea
            v-model="form.whatsapp_message_template"
            rows="3"
            class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm text-slate-900"
          />
          <div class="mt-2 flex flex-wrap gap-1.5">
            <button
              v-for="ph in placeholders"
              :key="ph"
              type="button"
              class="rounded-lg border border-slate-200 bg-slate-100 px-2 py-1 text-xs font-mono text-slate-700 hover:bg-slate-200"
              @click="insertPlaceholder(ph)"
            >
              + {{ ph }}
            </button>
          </div>
        </div>
      </div>
    </section>

    <div class="flex justify-end">
      <BaseButton type="submit" size="lg" :loading="saving">Simpan Pengaturan</BaseButton>
    </div>
  </form>
</template>
