<script setup>
import { itemImage } from '@/utils/itemImage'
import { computed, onMounted, ref } from 'vue'
import { Plus, Pencil, Trash2, Search, Package, Upload } from 'lucide-vue-next'
import api from '@/services/api'
import { useToastStore } from '@/stores/toast'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseInput from '@/components/ui/BaseInput.vue'
import BaseModal from '@/components/ui/BaseModal.vue'
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue'
import StatusBadge from '@/components/ui/StatusBadge.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import { formatCurrency, serviceModeLabel } from '@/utils/format'

const toast = useToastStore()

const items = ref([])
const loading = ref(true)
const search = ref('')
const modeFilter = ref('all')

const formModalOpen = ref(false)
const editingItem = ref(null)
const saving = ref(false)
const imageFile = ref(null)
const imagePreviewUrl = ref('')

const deleteTarget = ref(null)
const deleting = ref(false)

const form = ref({
  name: '',
  code: '',
  category: 'Umum',
  stock: 0,
  min_stock: 1,
  condition: 'Baik',
  location: '',
  price: 0,
  service_mode: 'borrow',
})

const filteredItems = computed(() => {
  const q = search.value.trim().toLowerCase()
  return items.value.filter((it) => {
    const matchSearch =
      !q || it.name.toLowerCase().includes(q) || it.code.toLowerCase().includes(q) || it.category.toLowerCase().includes(q)
    const matchMode = modeFilter.value === 'all' || it.service_mode === modeFilter.value
    return matchSearch && matchMode
  })
})

async function loadItems() {
  loading.value = true
  try {
    const { data } = await api.get('/items', { params: { limit: 200 } })
    items.value = data.data || []
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal memuat daftar barang.')
  } finally {
    loading.value = false
  }
}

onMounted(loadItems)

function openCreate() {
  editingItem.value = null
  imageFile.value = null
  imagePreviewUrl.value = ''
  form.value = {
    name: '',
    code: '',
    category: 'Umum',
    stock: 1,
    min_stock: 1,
    condition: 'Baik',
    location: '',
    price: 0,
    service_mode: 'borrow',
  }
  formModalOpen.value = true
}

function openEdit(item) {
  editingItem.value = item
  imageFile.value = null
  imagePreviewUrl.value = item.image_url || ''
  form.value = {
    name: item.name,
    code: item.code,
    category: item.category,
    stock: item.stock,
    min_stock: item.min_stock,
    condition: item.condition,
    location: item.location,
    price: item.price,
    service_mode: item.service_mode,
  }
  formModalOpen.value = true
}

function onImageChange(e) {
  const file = e.target.files?.[0]
  if (!file) return
  imageFile.value = file
  imagePreviewUrl.value = URL.createObjectURL(file)
}

async function submitForm() {
  if (!form.value.name.trim() || !form.value.code.trim()) {
    toast.error('Nama dan kode barang wajib diisi.')
    return
  }

  saving.value = true
  try {
    const fd = new FormData()
    fd.append('name', form.value.name.trim())
    fd.append('code', form.value.code.trim())
    fd.append('category', form.value.category.trim() || 'Umum')
    fd.append('stock', String(form.value.stock))
    fd.append('min_stock', String(form.value.min_stock))
    fd.append('condition', form.value.condition.trim() || 'Baik')
    fd.append('location', form.value.location.trim())
    fd.append('price', String(form.value.price || 0))
    fd.append('service_mode', form.value.service_mode)
    if (imageFile.value) {
      fd.append('image', imageFile.value)
    }

    if (editingItem.value) {
      await api.put(`/items/${editingItem.value.id}`, fd)
      toast.success('Data barang berhasil diperbarui.')
    } else {
      await api.post('/items', fd)
      toast.success('Barang baru berhasil ditambahkan.')
    }

    formModalOpen.value = false
    await loadItems()
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal menyimpan data barang.')
  } finally {
    saving.value = false
  }
}

async function confirmDelete() {
  if (!deleteTarget.value) return
  deleting.value = true
  try {
    await api.delete(`/items/${deleteTarget.value.id}`)
    toast.success(`Barang "${deleteTarget.value.name}" berhasil dihapus.`)
    deleteTarget.value = null
    await loadItems()
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal menghapus barang.')
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <div class="space-y-5">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div class="flex flex-1 flex-col gap-2.5 sm:flex-row">
        <div class="relative flex-1 sm:max-w-sm">
          <Search class="pointer-events-none absolute left-3.5 top-3 h-4 w-4 text-slate-400" />
          <input
            v-model="search"
            type="text"
            placeholder="Cari nama, kode, atau kategori..."
            class="w-full rounded-xl border border-slate-300 bg-white py-2.5 pl-10 pr-4 text-sm text-slate-900"
          />
        </div>
        <select
          v-model="modeFilter"
          class="rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900"
        >
          <option value="all">Semua Layanan</option>
          <option value="borrow">Pinjam Gratis</option>
          <option value="rent">Sewa Barang</option>
          <option value="both">Pinjam &amp; Sewa</option>
        </select>
      </div>

      <BaseButton @click="openCreate">
        <Plus class="h-4 w-4" />
        <span>Tambah Barang</span>
      </BaseButton>
    </div>

    <div v-if="loading" class="h-48 animate-pulse rounded-2xl border border-slate-200 bg-white" />

    <EmptyState
      v-else-if="filteredItems.length === 0"
      title="Belum ada data barang"
      description="Tambahkan barang inventaris desa agar dapat dipinjam atau disewa warga."
    >
      <template #action>
        <BaseButton @click="openCreate">Tambah Barang Pertama</BaseButton>
      </template>
    </EmptyState>

    <!-- Tampilan kartu untuk HP -->
    <div v-if="!loading && filteredItems.length > 0" class="grid gap-3 sm:grid-cols-2 lg:hidden">
      <article
        v-for="item in filteredItems"
        :key="`m-${item.id}`"
        class="rounded-2xl border border-slate-200 bg-white p-3 shadow-sm"
      >
        <div class="flex gap-3">
          <img
            v-if="itemImage(item)"
            :src="itemImage(item)"
            :alt="item.name"
            class="h-20 w-20 shrink-0 rounded-xl object-cover"
          />
          <div v-else class="flex h-20 w-20 shrink-0 items-center justify-center rounded-xl bg-slate-100 text-slate-400">
            <Package class="h-6 w-6" />
          </div>
          <div class="min-w-0 flex-1">
            <p class="font-semibold leading-snug text-slate-900">{{ item.name }}</p>
            <p class="text-xs text-slate-500">{{ item.code }} · {{ item.category }}</p>
            <div class="mt-1.5 flex flex-wrap items-center gap-1.5">
              <StatusBadge :variant="item.stock <= item.min_stock ? 'danger' : 'success'">
                {{ item.stock }} unit
              </StatusBadge>
              <span class="text-xs text-slate-600">
                {{ item.service_mode === 'borrow' ? 'Gratis' : `${formatCurrency(item.price)} / hari` }}
              </span>
            </div>
          </div>
        </div>
        <div class="mt-3 flex items-center justify-between border-t border-slate-100 pt-2.5">
          <p class="truncate text-xs text-slate-500">{{ item.location || '-' }} · {{ item.condition }}</p>
          <div class="flex shrink-0 items-center gap-1.5">
            <BaseButton size="sm" variant="outline" @click="openEdit(item)">
              <Pencil class="h-3.5 w-3.5" />
              <span>Edit</span>
            </BaseButton>
            <BaseButton size="sm" variant="ghost" class="text-red-600 hover:bg-red-50" @click="deleteTarget = item">
              <Trash2 class="h-3.5 w-3.5" />
            </BaseButton>
          </div>
        </div>
      </article>
    </div>

    <div v-if="!loading && filteredItems.length > 0" class="hidden overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm lg:block">
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-slate-200 text-sm">
          <thead class="bg-slate-50 text-left text-xs font-semibold uppercase tracking-wide text-slate-500">
            <tr>
              <th class="px-4 py-3">Barang</th>
              <th class="px-4 py-3">Kategori &amp; Lokasi</th>
              <th class="px-4 py-3">Stok</th>
              <th class="px-4 py-3">Layanan &amp; Tarif</th>
              <th class="px-4 py-3">Kondisi</th>
              <th class="px-4 py-3 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="item in filteredItems" :key="item.id" class="hover:bg-slate-50/70">
              <td class="px-4 py-3">
                <div class="flex items-center gap-3">
                  <img
                    v-if="itemImage(item)"
                    :src="itemImage(item)"
                    :alt="item.name"
                    class="h-11 w-11 rounded-xl border border-slate-200 object-cover"
                  />
                  <div v-else class="flex h-11 w-11 items-center justify-center rounded-lg bg-slate-100 text-slate-400">
                    <Package class="h-5 w-5" />
                  </div>
                  <div>
                    <p class="font-semibold text-slate-900">{{ item.name }}</p>
                    <p class="text-xs text-slate-500">{{ item.code }}</p>
                  </div>
                </div>
              </td>
              <td class="px-4 py-3">
                <p class="font-medium text-slate-800">{{ item.category }}</p>
                <p class="text-xs text-slate-500">{{ item.location || '-' }}</p>
              </td>
              <td class="px-4 py-3">
                <StatusBadge :variant="item.stock <= item.min_stock ? 'danger' : 'success'">
                  {{ item.stock }} unit
                </StatusBadge>
                <p class="mt-1 text-[11px] text-slate-400">Min: {{ item.min_stock }}</p>
              </td>
              <td class="px-4 py-3">
                <p class="font-medium text-slate-800">{{ serviceModeLabel(item.service_mode) }}</p>
                <p class="text-xs text-slate-500">
                  {{ item.service_mode === 'borrow' ? 'Gratis' : `${formatCurrency(item.price)} / hari` }}
                </p>
              </td>
              <td class="px-4 py-3 text-slate-700">{{ item.condition }}</td>
              <td class="px-4 py-3 text-right">
                <div class="inline-flex items-center gap-1.5">
                  <BaseButton size="sm" variant="outline" @click="openEdit(item)">
                    <Pencil class="h-3.5 w-3.5" />
                    <span>Edit</span>
                  </BaseButton>
                  <BaseButton size="sm" variant="ghost" class="text-red-600 hover:bg-red-50" @click="deleteTarget = item">
                    <Trash2 class="h-3.5 w-3.5" />
                  </BaseButton>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Modal Tambah/Edit Barang -->
    <BaseModal
      :open="formModalOpen"
      :title="editingItem ? 'Edit Data Barang' : 'Tambah Barang Baru'"
      max-width="max-w-xl"
      @close="formModalOpen = false"
    >
      <form class="space-y-4" @submit.prevent="submitForm">
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <BaseInput v-model="form.name" label="Nama Barang" required placeholder="Contoh: Tenda Acara" />
          <BaseInput v-model="form.code" label="Kode Unik" required placeholder="Contoh: INV-CMG-009" />
        </div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <BaseInput v-model="form.category" label="Kategori" required placeholder="Contoh: Sarana Acara" />
          <BaseInput v-model="form.location" label="Lokasi Penyimpanan" placeholder="Contoh: Gudang Balai Desa" />
        </div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <BaseInput v-model="form.stock" type="number" min="0" label="Stok Saat Ini" required />
          <BaseInput v-model="form.min_stock" type="number" min="0" label="Batas Stok Min" required />
          <BaseInput v-model="form.condition" label="Kondisi" placeholder="Baik" />
        </div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <label class="mb-1.5 block text-sm font-medium text-slate-700">Mode Layanan</label>
            <select
              v-model="form.service_mode"
              class="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900"
            >
              <option value="borrow">Pinjam Gratis</option>
              <option value="rent">Sewa Barang</option>
              <option value="both">Pinjam Gratis &amp; Sewa</option>
            </select>
          </div>
          <BaseInput
            v-model="form.price"
            type="number"
            min="0"
            label="Harga Sewa / Hari (Rp)"
            :disabled="form.service_mode === 'borrow'"
          />
        </div>

        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Foto Barang (Opsional)</label>
          <label class="flex cursor-pointer items-center justify-center gap-2 rounded-xl border border-dashed border-slate-300 px-4 py-3 text-sm text-slate-600 hover:bg-slate-50">
            <Upload class="h-4 w-4" />
            <span>{{ imageFile ? imageFile.name : 'Pilih gambar JPG/PNG/WEBP' }}</span>
            <input type="file" accept=".jpg,.jpeg,.png,.webp" class="hidden" @change="onImageChange" />
          </label>
          <img
            v-if="imagePreviewUrl"
            :src="imagePreviewUrl"
            alt="Preview barang"
            class="mt-3 h-32 w-full rounded-xl border border-slate-200 bg-slate-50 object-contain"
          />
        </div>

        <div class="flex justify-end gap-2 pt-2">
          <BaseButton variant="outline" @click="formModalOpen = false">Batal</BaseButton>
          <BaseButton type="submit" :loading="saving">Simpan Barang</BaseButton>
        </div>
      </form>
    </BaseModal>

    <ConfirmDialog
      :open="Boolean(deleteTarget)"
      title="Hapus Barang"
      :message="`Apakah Anda yakin ingin menghapus '${deleteTarget?.name}'? Barang yang masih dipinjam tidak dapat dihapus.`"
      confirm-text="Ya, Hapus"
      danger
      :loading="deleting"
      @close="deleteTarget = null"
      @confirm="confirmDelete"
    />
  </div>
</template>
