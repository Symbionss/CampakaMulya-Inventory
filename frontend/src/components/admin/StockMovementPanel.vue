<script setup>
import { computed, onMounted, ref } from 'vue'
import { ArrowDownToLine, ArrowUpFromLine } from 'lucide-vue-next'
import api from '@/services/api'
import { useToastStore } from '@/stores/toast'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseInput from '@/components/ui/BaseInput.vue'
import StatusBadge from '@/components/ui/StatusBadge.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import { formatCurrency, formatDateTime, todayISO } from '@/utils/format'

const props = defineProps({
  mode: {
    type: String,
    required: true,
    validator: (v) => ['in', 'out'].includes(v),
  },
})

const toast = useToastStore()

const items = ref([])
const transactions = ref([])
const loading = ref(true)
const submitting = ref(false)

const form = ref({
  item_id: '',
  quantity: 1,
  date: todayISO(),
  total_price: 0,
  notes: '',
})

const isStockIn = computed(() => props.mode === 'in')

const selectedItem = computed(() =>
  items.value.find((it) => String(it.id) === String(form.value.item_id)) || null
)

const stockInsufficient = computed(() => {
  if (isStockIn.value || !selectedItem.value) return false
  return Number(form.value.quantity || 0) > selectedItem.value.stock
})

async function loadData() {
  loading.value = true
  try {
    const [itemsRes, txRes] = await Promise.all([
      api.get('/items', { params: { limit: 200 } }),
      api.get('/transactions', { params: { type: props.mode, limit: 50 } }),
    ])
    items.value = itemsRes.data.data || []
    transactions.value = txRes.data.data || []
    if (!form.value.item_id && items.value.length > 0) {
      form.value.item_id = String(items.value[0].id)
    }
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal memuat data transaksi.')
  } finally {
    loading.value = false
  }
}

onMounted(loadData)

async function handleSubmit() {
  if (!form.value.item_id) {
    toast.error('Silakan pilih barang terlebih dahulu.')
    return
  }
  if (Number(form.value.quantity) <= 0) {
    toast.error('Jumlah barang minimal 1 unit.')
    return
  }
  if (stockInsufficient.value) {
    toast.error(`Stok "${selectedItem.value.name}" tidak cukup (tersisa ${selectedItem.value.stock} unit).`)
    return
  }

  submitting.value = true
  try {
    const endpoint = isStockIn.value ? '/transactions/in' : '/transactions/out'
    await api.post(endpoint, {
      item_id: Number(form.value.item_id),
      quantity: Number(form.value.quantity),
      date: form.value.date,
      total_price: Number(form.value.total_price || 0),
      notes: form.value.notes.trim(),
    })

    toast.success(isStockIn.value ? 'Barang masuk berhasil dicatat dan stok bertambah.' : 'Barang keluar berhasil dicatat dan stok berkurang.')
    form.value.quantity = 1
    form.value.total_price = 0
    form.value.notes = ''
    await loadData()
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal menyimpan transaksi stok.')
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
    <!-- Form Pencatatan -->
    <div class="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm lg:col-span-1">
      <div class="flex items-center gap-2.5">
        <div
          class="flex h-9 w-9 items-center justify-center rounded-xl"
          :class="isStockIn ? 'bg-emerald-100 text-emerald-700' : 'bg-amber-100 text-amber-700'"
        >
          <ArrowDownToLine v-if="isStockIn" class="h-5 w-5" />
          <ArrowUpFromLine v-else class="h-5 w-5" />
        </div>
        <div>
          <h2 class="text-base font-bold text-slate-900">
            {{ isStockIn ? 'Catat Barang Masuk' : 'Catat Barang Keluar' }}
          </h2>
          <p class="text-xs text-slate-500">
            {{ isStockIn ? 'Menambah jumlah stok inventaris' : 'Mengurangi stok inventaris desa' }}
          </p>
        </div>
      </div>

      <form class="mt-5 space-y-4" @submit.prevent="handleSubmit">
        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">
            Pilih Barang <span class="text-red-500">*</span>
          </label>
          <select
            v-model="form.item_id"
            class="w-full rounded-xl border border-slate-300 bg-white px-3.5 py-2.5 text-sm text-slate-900"
          >
            <option value="" disabled>Pilih barang...</option>
            <option v-for="it in items" :key="it.id" :value="String(it.id)">
              {{ it.name }} (Stok: {{ it.stock }})
            </option>
          </select>
        </div>

        <BaseInput
          v-model="form.quantity"
          type="number"
          min="1"
          label="Jumlah Unit"
          required
          :error="stockInsufficient ? `Stok hanya tersedia ${selectedItem?.stock} unit.` : ''"
        />

        <BaseInput
          v-model="form.date"
          type="date"
          label="Tanggal Transaksi"
          required
        />

        <BaseInput
          v-model="form.total_price"
          type="number"
          min="0"
          label="Nilai / Total Harga (Rp, Opsional)"
          placeholder="0"
        />

        <div>
          <label class="mb-1.5 block text-sm font-medium text-slate-700">Catatan</label>
          <textarea
            v-model="form.notes"
            rows="2"
            :placeholder="isStockIn ? 'Contoh: Pengadaan APBDes atau hibah' : 'Contoh: Rusak/dihapuskan atau pemakaian internal'"
            class="w-full rounded-xl border border-slate-300 px-3.5 py-2.5 text-sm text-slate-900 placeholder:text-slate-400"
          />
        </div>

        <BaseButton type="submit" block :loading="submitting" :disabled="stockInsufficient">
          {{ isStockIn ? 'Simpan Barang Masuk' : 'Simpan Barang Keluar' }}
        </BaseButton>
      </form>
    </div>

    <!-- Riwayat Transaksi -->
    <div class="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm lg:col-span-2">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-base font-bold text-slate-900">
            {{ isStockIn ? 'Riwayat Barang Masuk' : 'Riwayat Barang Keluar' }}
          </h2>
          <p class="text-xs text-slate-500">50 catatan transaksi terbaru</p>
        </div>
        <BaseButton size="sm" variant="outline" @click="loadData">Muat Ulang</BaseButton>
      </div>

      <div v-if="loading" class="mt-4 space-y-2">
        <div v-for="n in 4" :key="n" class="h-12 animate-pulse rounded-xl bg-slate-100" />
      </div>

      <EmptyState
        v-else-if="transactions.length === 0"
        class="mt-4"
        title="Belum ada riwayat transaksi"
        description="Transaksi yang dicatat akan muncul pada daftar ini."
      />

      <div v-else class="mt-4 overflow-x-auto">
        <table class="w-full min-w-[720px] divide-y divide-slate-200 text-sm print:min-w-0">
          <thead>
            <tr class="text-left text-xs font-semibold uppercase tracking-wide text-slate-500">
              <th class="py-2.5 pr-4">Tanggal</th>
              <th class="py-2.5 pr-4">Barang</th>
              <th class="py-2.5 pr-4">Jumlah</th>
              <th class="py-2.5 pr-4">Nilai</th>
              <th class="py-2.5 pr-4">Petugas</th>
              <th class="py-2.5">Catatan</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="tx in transactions" :key="tx.id">
              <td class="whitespace-nowrap py-3 pr-4 text-xs text-slate-600">{{ formatDateTime(tx.date) }}</td>
              <td class="py-3 pr-4 font-medium text-slate-900">{{ tx.item_name }}</td>
              <td class="py-3 pr-4">
                <StatusBadge :variant="isStockIn ? 'success' : 'warning'">
                  {{ isStockIn ? '+' : '-' }}{{ tx.quantity }} unit
                </StatusBadge>
              </td>
              <td class="whitespace-nowrap py-3 pr-4 text-slate-700">{{ formatCurrency(tx.total_price) }}</td>
              <td class="py-3 pr-4 text-xs text-slate-600">{{ tx.user_name || '-' }}</td>
              <td class="py-3 text-xs text-slate-600">{{ tx.notes || '-' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
