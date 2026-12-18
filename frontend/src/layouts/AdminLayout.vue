<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import {
  LayoutDashboard,
  Package,
  ArrowDownToLine,
  ArrowUpFromLine,
  ClipboardList,
  FileText,
  BarChart3,
  Settings,
  Menu,
  X,
  ChevronLeft,
  ChevronRight,
  ExternalLink,
  KeyRound,
  LogOut,
  Leaf,
} from 'lucide-vue-next'
import api from '@/services/api'
import { IDLE_TIMEOUT_MS } from '@/services/session'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import BaseModal from '@/components/ui/BaseModal.vue'
import BaseInput from '@/components/ui/BaseInput.vue'
import BaseButton from '@/components/ui/BaseButton.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const toast = useToastStore()

const collapsed = ref(false)
const mobileMenuOpen = ref(false)

const passwordModalOpen = ref(false)
const changingPassword = ref(false)
const pwForm = ref({
  current_password: '',
  new_password: '',
  confirm_password: '',
})

const navItems = [
  { to: '/admin', label: 'Dashboard Ringkas', icon: LayoutDashboard, exact: true },
  { to: '/admin/items', label: 'Data Barang', icon: Package },
  { to: '/admin/stock-in', label: 'Barang Masuk', icon: ArrowDownToLine },
  { to: '/admin/stock-out', label: 'Barang Keluar', icon: ArrowUpFromLine },
  { to: '/admin/borrowings', label: 'Peminjaman & Kembali', icon: ClipboardList },
  { to: '/admin/reports', label: 'Laporan (PDF/Excel)', icon: FileText },
  { to: '/admin/analytics', label: 'Analitik Grafik', icon: BarChart3 },
  { to: '/admin/settings', label: 'Pengaturan', icon: Settings },
]

const currentPageTitle = computed(() => route.meta?.pageTitle || 'Panel Admin')

function isActive(item) {
  if (item.exact) return route.path === item.to
  return route.path.startsWith(item.to)
}

function handleLogout() {
  auth.logout()
  toast.info('Anda telah keluar dari panel admin.')
  router.push('/login')
}

// Keluar otomatis bila panel admin dibiarkan tanpa aktivitas.
const ACTIVITY_EVENTS = ['mousemove', 'mousedown', 'keydown', 'scroll', 'touchstart']
let idleTimer = null

function handleIdleTimeout() {
  auth.logout()
  toast.info('Sesi berakhir karena tidak ada aktivitas. Silakan login kembali.')
  router.push({ name: 'login', query: { redirect: route.fullPath } })
}

function resetIdleTimer() {
  clearTimeout(idleTimer)
  idleTimer = setTimeout(handleIdleTimeout, IDLE_TIMEOUT_MS)
}

onMounted(() => {
  ACTIVITY_EVENTS.forEach((e) => window.addEventListener(e, resetIdleTimer, { passive: true }))
  resetIdleTimer()
})

onBeforeUnmount(() => {
  clearTimeout(idleTimer)
  ACTIVITY_EVENTS.forEach((e) => window.removeEventListener(e, resetIdleTimer))
})

async function submitChangePassword() {
  if (pwForm.value.new_password.length < 6) {
    toast.error('Password baru minimal 6 karakter.')
    return
  }
  if (pwForm.value.new_password !== pwForm.value.confirm_password) {
    toast.error('Konfirmasi password baru tidak cocok.')
    return
  }

  changingPassword.value = true
  try {
    await api.post('/auth/change-password', {
      current_password: pwForm.value.current_password,
      new_password: pwForm.value.new_password,
    })
    toast.success('Password berhasil diperbarui.')
    passwordModalOpen.value = false
    pwForm.value = { current_password: '', new_password: '', confirm_password: '' }
  } catch (err) {
    toast.error(err.friendlyMessage || 'Gagal mengganti password.')
  } finally {
    changingPassword.value = false
  }
}
</script>

<template>
  <div class="flex min-h-screen text-slate-800">
    <!-- Mobile Backdrop -->
    <div
      v-if="mobileMenuOpen"
      class="fixed inset-0 z-40 bg-slate-900/50 lg:hidden"
      @click="mobileMenuOpen = false"
    />

    <!-- Sidebar -->
    <aside
      class="print:hidden fixed inset-y-0 left-0 z-50 flex flex-col border-r border-white/60 bg-white/85 backdrop-blur-md transition-all duration-200 lg:static"
      :class="[
        collapsed ? 'lg:w-20' : 'lg:w-64',
        mobileMenuOpen ? 'w-64 translate-x-0' : '-translate-x-full lg:translate-x-0',
      ]"
    >
      <div class="flex h-16 items-center justify-between border-b border-slate-200 px-4">
        <div class="flex items-center gap-2.5 overflow-hidden">
          <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-emerald-700 text-white">
            <Leaf class="h-5 w-5" />
          </div>
          <div v-show="!collapsed" class="min-w-0">
            <p class="truncate font-display text-base font-bold text-emerald-800">Campaka Mulya</p>
            <p class="truncate text-[11px] text-slate-500">Admin Inventaris</p>
          </div>
        </div>

        <button
          type="button"
          class="hidden rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700 lg:inline-flex"
          :title="collapsed ? 'Perlebar sidebar' : 'Lipat sidebar'"
          @click="collapsed = !collapsed"
        >
          <ChevronRight v-if="collapsed" class="h-4 w-4" />
          <ChevronLeft v-else class="h-4 w-4" />
        </button>

        <button
          type="button"
          class="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 lg:hidden"
          @click="mobileMenuOpen = false"
        >
          <X class="h-5 w-5" />
        </button>
      </div>

      <nav class="flex-1 space-y-1 overflow-y-auto p-3">
        <RouterLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          class="flex items-center gap-3 rounded-full px-3.5 py-2.5 text-sm font-medium transition"
          :class="isActive(item)
            ? 'bg-emerald-700 text-white shadow-sm'
            : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900'"
          :title="collapsed ? item.label : ''"
          @click="mobileMenuOpen = false"
        >
          <component :is="item.icon" class="h-5 w-5 shrink-0" />
          <span v-show="!collapsed" class="truncate">{{ item.label }}</span>
        </RouterLink>
      </nav>

      <div class="border-t border-slate-200 p-3">
        <RouterLink
          to="/"
          class="flex items-center gap-3 rounded-xl px-3 py-2 text-sm font-medium text-slate-600 hover:bg-slate-100 hover:text-slate-900"
        >
          <ExternalLink class="h-4 w-4 shrink-0" />
          <span v-show="!collapsed">Portal Warga</span>
        </RouterLink>
      </div>
    </aside>

    <!-- Main Area -->
    <div class="flex min-w-0 flex-1 flex-col">
      <header class="print:hidden sticky top-0 z-30 flex h-16 items-center justify-between gap-3 border-b border-white/60 bg-white/80 px-4 backdrop-blur-md sm:px-6">
        <div class="flex min-w-0 items-center gap-3">
          <button
            type="button"
            class="rounded-lg p-2 text-slate-600 hover:bg-slate-100 lg:hidden"
            @click="mobileMenuOpen = true"
          >
            <Menu class="h-5 w-5" />
          </button>
          <h1 class="truncate text-base font-bold text-slate-900 sm:text-lg">{{ currentPageTitle }}</h1>
        </div>

        <div class="flex items-center gap-2">
          <span class="hidden text-sm text-slate-600 xl:inline">
            {{ auth.user?.full_name || 'Admin' }}
          </span>
          <BaseButton size="sm" variant="outline" @click="passwordModalOpen = true">
            <KeyRound class="h-4 w-4" />
            <span class="hidden sm:inline">Ganti Password</span>
          </BaseButton>
          <BaseButton size="sm" variant="outline" @click="handleLogout">
            <LogOut class="h-4 w-4" />
            <span class="hidden sm:inline">Keluar</span>
          </BaseButton>
        </div>
      </header>

      <main class="flex-1 p-4 sm:p-6">
        <div class="mx-auto w-full max-w-[1600px]">
          <RouterView />
        </div>
      </main>
    </div>

    <!-- Modal Ganti Password -->
    <BaseModal
      :open="passwordModalOpen"
      title="Ganti Password Akun"
      max-width="max-w-md"
      @close="passwordModalOpen = false"
    >
      <form class="space-y-4" @submit.prevent="submitChangePassword">
        <BaseInput
          v-model="pwForm.current_password"
          type="password"
          label="Password Saat Ini"
          required
          placeholder="Masukkan password lama"
        />
        <BaseInput
          v-model="pwForm.new_password"
          type="password"
          label="Password Baru"
          required
          placeholder="Minimal 6 karakter"
        />
        <BaseInput
          v-model="pwForm.confirm_password"
          type="password"
          label="Ulangi Password Baru"
          required
          placeholder="Ketik ulang password baru"
        />
        <div class="flex justify-end gap-2 pt-2">
          <BaseButton variant="outline" @click="passwordModalOpen = false">Batal</BaseButton>
          <BaseButton type="submit" :loading="changingPassword">Simpan Password</BaseButton>
        </div>
      </form>
    </BaseModal>
  </div>
</template>
