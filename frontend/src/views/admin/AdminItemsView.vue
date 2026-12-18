<script setup>
import { itemImage } from '@/utils/itemImage'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { Plus, Pencil, Trash2, Search, Package, Upload, ArrowDownToLine, ArrowUpFromLine, X } from 'lucide-vue-next'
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

const CONDITION_OPTIONS = ['Baik', 'Rusak Ringan', 'Rusak Berat']
const DEFAULT_CODE_PREFIX = 'INV-CMG-'

const items = ref([])
const loading = ref(true)
const search = ref('')
const modeFilter = ref('all')

const formModalOpen = ref(false)
const editingItem = ref(null)
const saving = ref(false)
const imageFile = ref(null)
const imagePreviewUrl = ref('')
const removeImage = ref(false)
const fileInput = ref(null)

const deleteTarget = ref(null)
const deleting = ref(false)

const form = ref(emptyForm())

function emptyForm() {
  return {
    name: '',
    code: '',
    category: '',
    stock: 1,
    min_stock: 1,
    condition: 'Baik',
    location: '',
    price: 0,
    service_mode: 'borrow',
  }
}

const isFiltering = computed(() => search.value.trim() !== '' || modeFilter.value !== 'all')

// Filter mengikuti portal warga: "Bisa Dipinjam"/"Bisa Disewa" ikut menampilkan barang pinjam & sewa.
const filteredItems = computed(() => {
  const q = search.value.trim().toLowerCase()
  return items.value.filter((it) => {
    const matchSearch =
      !q || it.name.toLowerCase().includes(q) || it.code.toLowerCase().includes(q) || it.category.toLowerCase().includes(q)
    const matchMode =
      modeFilter.value === 'all' ||
      it.service_mode === modeFilter.value ||
      (modeFilter.value !== 'both' && it.service_mode === 'both')
    return matchSearch && matchMode
  })
})

// Kategori yang sudah ada disarankan saat mengetik, supaya tidak muncul
// kategori kembar karena beda penulisan ("Sarana Acara" vs "sarana acara").
const existingCategories = computed(() =>
  [...new Set(items.value.map((it) => it.category).filter(Boolean))].sort((a, b) => a.localeCompare(b, 'id')),
)

const conditionOptions = computed(() => {
  const current = form.value.condition
  return current && !CONDITION_OPTIONS.includes(current) ? [...CONDITION_OPTIONS, current] : CONDITION_OPTIONS
})

// Kode berikutnya: ambil awalan yang paling sering dipakai lalu nomor terbesar + 1.
function suggestNextCode() {
  const counts = new Map()
  let width = 3
  for (const it of items.value) {
    const m = /^(.*?)(\d+)$/.exec(it.code || '')
    if (!m) continue
    const entry = counts.get(m[1]) || { count: 0, max: 0 }
    entry.count += 1
    entry.max = Math.max(entry.max, Number(m[2]))
    counts.set(m[1], entry)
    width = Math.max(width, m[2].length)
  }
  let prefix = DEFAULT_CODE_PREFIX
  let best = { count: 0, max: 0 }
  for (const [p, entry] of counts) {
    if (entry.count > best.count) {
      prefix = p
      best = entry
    }
  }
  return `${prefix}${String(best.max + 1).padStart(width, '0')}`
}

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

function resetFilters() {
  search.value = ''
  modeFilter.value = 'all'
}

function setPreview(url) {
  if (imagePreviewUrl.value.startsWith('blob:')) URL.revokeObjectURL(imagePreviewUrl.value)
  imagePreviewUrl.value = url
}

onUnmounted(() => setPreview(''))

function openCreate() {
  editingItem.value = null
  imageFile.value = null
  removeImage.value = false
  setPreview('')
  form.value = { ...emptyForm(), code: suggestNextCode() }
  formModalOpen.value = true
}

function openEdit(item) {
  editingItem.value = item
  imageFile.value = null
  removeImage.value = false
  setPreview(item.image_url || '')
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

// Barang tanpa foto unggahan memakai foto contoh bawaan; tampilkan juga di form
// supaya petugas tidak mengira fotonya hilang.
const fallbackPreview = computed(() => {
  if (imagePreviewUrl.value) return ''
  return itemImage({ name: form.value.name, category: form.value.category })
})

const canRemoveImage = computed(() => Boolean(imagePreviewUrl.value))

function onImageChange(e) {
  const file = e.target.files?.[0]
  if (!file) return
  imageFile.value = file
  removeImage.value = false
  setPreview(URL.createObjectURL(file))
}

function clearImage() {
  if (imageFile.value) {
    // Batalkan pilihan file baru; kembali ke foto yang tersimpan (jika ada).
    imageFile.value = null
    setPreview(removeImage.value ? '' : editingItem.value?.image_url || '')
  } else {
    removeImage.value = true
    setPreview('')
  }
  if (fileInput.value) fileInput.value.value = ''
}

const priceRequired = computed(() => form.value.service_mode !== 'borrow')

async function submitForm() {
  if (!form.value.name.trim() || !form.value.code.trim() || !form.value.category.trim()) {
    toast.error('Nama, kode, dan kategori barang wajib diisi.')
    return
  }
  if (priceRequired.value && !(Number(form.value.price) > 0)) {
    toast.error('Isi harga sewa per hari untuk barang yang bisa disewa.')
    return
  }

  saving.value = true
  try {
    const fd = new FormData()
    fd.append('name', form.value.name.trim())
    fd.append('code', form.value.code.trim())
    fd.append('category', form.value.category.trim())
    // Stok hanya dikirim saat menambah barang; setelah itu lewat Barang Masuk/Keluar.
    if (!editingItem.value) fd.append('stock', String(form.value.stock))
    fd.append('min_stock', String(form.value.min_stock))
    fd.append('condition', form.value.condition || 'Baik')
    fd.append('location', (form.value.location || '').trim())
    fd.append('price', priceRequired.value ? String(form.value.price) : '0')
    fd.append('service_mode', form.value.service_mode)
    if (imageFile.value) {
      fd.append('image', imageFile.value)
    } else if (editingItem.value && removeImage.value) {
      fd.append('remove_image', 'true')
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
          <option value="borrow">Bisa Dipinjam</option>
          <option value="rent">Bisa Disewa</option>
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
      v-else-if="filteredItems.length === 0 && isFiltering"
      title="Barang tidak ditemukan"
      description="Tidak ada barang yang cocok dengan pencarian atau filter ini."
    >
      <template #action>
        <BaseButton variant="outline" @click="resetFilters">Hapus Pencarian &amp; Filter</BaseButton>
      </template>
    </EmptyState>

    <EmptyState
      v-else-if="filteredItems.length === 0"
      title="Belum ada data barang"
      description="Tambahkan barang inventaris desa supaya bisa dipinjam atau disewa warga."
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
            <BaseButton size="sm" variant="outline" :aria-label="`Edit ${item.name}`" @click="openEdit(item)">
              <Pencil class="h-3.5 w-3.5" />
              <span>Edit</span>
            </BaseButton>
            <BaseButton size="sm" variant="ghost" class="text-red-600 hover:bg-red-50" :aria-label="`Hapus ${item.name}`" :title="`Hapus ${item.name}`" @click="deleteTarget = item">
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
                  <BaseButton size="sm" variant="outline" :aria-label="`Edit ${item.name}`" @click="openEdit(item)">
                    <Pencil class="h-3.5 w-3.5" />
                    <span>Edit</span>
                  </BaseButton>
                  <BaseButton size="sm" variant="ghost" class="text-red-600 hover:bg-red-50" :aria-label="`Hapus ${item.name}`" :title="`Hapus ${item.name}`" @click="deleteTarget = item">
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
      <form id="item-form" class="space-y-4" @submit.prevent="submitForm">
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <BaseInput id="item-name" v-model="form.name" label="Nama Barang" required placeholder="Contoh: Tenda Acara" />
          <BaseInput
            id="item-code"
            v-model="form.code"
            label="Kode Unik"
            required
            placeholder="Contoh: INV-CMG-009"
            :hint="editingItem ? '' : 'Diisi otomatis, boleh diubah.'"
          />
        </div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <label for="item-category" class="mb-1.5 block text-sm font-medium text-slate-700">
              Kategori <span class="text-red-500">*</span>
            </label>
            <input
              id="item-category"
              v-model="form.category"
              list="item-category-options"
              required
              autocomplete="off"
              placeholder="Pilih atau ketik kategori"
              class="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900 placeholder:text-slate-400"
            />
            <datalist id="item-category-options">
              <option v-for="cat in existingCategories" :key="cat" :value="cat" />
            </datalist>
          </div>
          <BaseInput id="item-location" v-model="form.location" label="Lokasi Penyimpanan" placeholder="Contoh: Gudang Balai Desa" />
        </div>

        <div class="grid grid-cols-2 gap-4" :class="editingItem ? '' : 'sm:grid-cols-3'">
          <BaseInput
            v-if="!editingItem"
            id="item-stock"
            v-model="form.stock"
            type="number"
            min="0"
            label="Stok Awal"
            required
          />
          <BaseInput
            id="item-min-stock"
            v-model="form.min_stock"
            type="number"
            min="0"
            label="Batas Stok Min"
            required
          />
          <div :class="editingItem ? '' : 'col-span-2 sm:col-span-1'">
            <label for="item-condition" class="mb-1.5 block text-sm font-medium text-slate-700">Kondisi</label>
            <select
              id="item-condition"
              v-model="form.condition"
              class="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900"
            >
              <option v-for="c in conditionOptions" :key="c" :value="c">{{ c }}</option>
            </select>
          </div>
        </div>

        <!-- Saat edit, stok hanya ditampilkan: perubahan stok lewat Barang Masuk/Keluar agar tercatat. -->
        <div
          v-if="editingItem"
          class="flex flex-col gap-3 rounded-xl border border-slate-200 bg-slate-50 px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
        >
          <div>
            <p class="text-xs text-slate-500">Stok saat ini</p>
            <p class="text-lg font-bold text-slate-900">{{ editingItem.stock }} unit</p>
            <p class="text-[11px] text-slate-500">Ubah stok lewat Barang Masuk/Keluar supaya tercatat di riwayat.</p>
          </div>
          <div class="flex shrink-0 gap-2">
            <RouterLink
              to="/admin/stock-in"
              class="inline-flex items-center gap-1.5 rounded-full border border-slate-300 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-100"
            >
              <ArrowDownToLine class="h-3.5 w-3.5" /> Barang Masuk
            </RouterLink>
            <RouterLink
              to="/admin/stock-out"
              class="inline-flex items-center gap-1.5 rounded-full border border-slate-300 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-100"
            >
              <ArrowUpFromLine class="h-3.5 w-3.5" /> Barang Keluar
            </RouterLink>
          </div>
        </div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <label for="item-mode" class="mb-1.5 block text-sm font-medium text-slate-700">Mode Layanan</label>
            <select
              id="item-mode"
              v-model="form.service_mode"
              class="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900"
            >
              <option value="borrow">Pinjam Gratis</option>
              <option value="rent">Sewa Barang</option>
              <option value="both">Pinjam Gratis &amp; Sewa</option>
            </select>
          </div>
          <BaseInput
            v-if="priceRequired"
            id="item-price"
            v-model="form.price"
            type="number"
            min="1"
            label="Harga Sewa / Hari (Rp)"
            required
          />
          <div v-else>
            <p class="mb-1.5 text-sm font-medium text-slate-700">Harga Sewa / Hari</p>
            <p class="rounded-xl bg-slate-100 px-3.5 py-2.5 text-sm text-slate-500">Gratis (tidak disewakan)</p>
          </div>
        </div>

        <div>
          <p class="mb-1.5 text-sm font-medium text-slate-700">Foto Barang (Opsional)</p>
          <div class="flex items-center gap-3">
            <div class="relative h-20 w-20 shrink-0 overflow-hidden rounded-xl border border-slate-200 bg-slate-50">
              <img v-if="imagePreviewUrl" :src="imagePreviewUrl" alt="Foto barang" class="h-full w-full object-cover" />
              <img v-else-if="fallbackPreview" :src="fallbackPreview" alt="Foto contoh" class="h-full w-full object-cover opacity-80" />
              <div v-else class="flex h-full w-full items-center justify-center text-slate-300">
                <Package class="h-7 w-7" />
              </div>
            </div>
            <div class="min-w-0 flex-1 space-y-2">
              <p class="truncate text-xs text-slate-500">
                <template v-if="imageFile">{{ imageFile.name }}</template>
                <template v-else-if="imagePreviewUrl">Foto yang diunggah</template>
                <template v-else-if="fallbackPreview">Memakai foto contoh bawaan</template>
                <template v-else>Belum ada foto</template>
              </p>
              <div class="flex flex-wrap gap-2">
                <label
                  class="inline-flex cursor-pointer items-center gap-1.5 rounded-full border border-slate-300 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                >
                  <Upload class="h-3.5 w-3.5" />
                  {{ imagePreviewUrl ? 'Ganti Foto' : 'Unggah Foto' }}
                  <input
                    ref="fileInput"
                    type="file"
                    accept=".jpg,.jpeg,.png,.webp"
                    class="sr-only"
                    @change="onImageChange"
                  />
                </label>
                <button
                  v-if="canRemoveImage"
                  type="button"
                  class="inline-flex items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-semibold text-red-600 hover:bg-red-50"
                  @click="clearImage"
                >
                  <X class="h-3.5 w-3.5" />
                  {{ imageFile ? 'Batalkan' : 'Hapus Foto' }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </form>

      <template #footer>
        <div class="flex justify-end gap-2">
          <BaseButton variant="outline" @click="formModalOpen = false">Batal</BaseButton>
          <BaseButton type="submit" form="item-form" :loading="saving">Simpan Barang</BaseButton>
        </div>
      </template>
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
