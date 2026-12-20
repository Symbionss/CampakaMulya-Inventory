<script setup>
import { ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { ArrowLeft, Eye, EyeOff, Leaf, MapPin } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import BaseButton from '@/components/ui/BaseButton.vue'
import PoweredByCard from '@/components/public/PoweredByCard.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const toast = useToastStore()

const username = ref('')
const password = ref('')
const showPassword = ref(false)
const loading = ref(false)
const errorMessage = ref(route.query.expired ? 'Sesi Anda telah berakhir. Silakan login kembali.' : '')

async function handleSubmit() {
  errorMessage.value = ''
  loading.value = true
  try {
    const loggedInUser = await auth.login({
      username: username.value.trim(),
      password: password.value,
    })
    toast.success(`Selamat datang, ${loggedInUser?.full_name || 'Admin'}!`)
    const redirectTarget = typeof route.query.redirect === 'string' && route.query.redirect.startsWith('/admin')
      ? route.query.redirect
      : '/admin'
    await router.push(redirectTarget)
  } catch (err) {
    errorMessage.value = err.friendlyMessage || 'Login gagal. Periksa username dan password Anda.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="relative flex min-h-screen flex-col">
    <!-- Latar: foto lembah hutan desa -->
    <div aria-hidden="true" class="fixed inset-0 -z-0">
      <img src="/images/hero-desa.webp" alt="" class="h-full w-full object-cover object-center" />
      <div class="absolute inset-0 bg-gradient-to-b from-emerald-950/30 via-emerald-950/10 to-emerald-950/50" />
    </div>

    <header class="relative z-10 px-5 pt-5 sm:px-8 sm:pt-7">
      <RouterLink
        to="/"
        class="inline-flex items-center gap-1.5 rounded-full bg-white/15 px-4 py-2 text-sm font-medium text-white ring-1 ring-white/30 backdrop-blur-md transition hover:bg-white/25"
      >
        <ArrowLeft class="h-4 w-4" />
        <span>Kembali ke Portal Warga</span>
      </RouterLink>
    </header>

    <main class="relative z-10 flex flex-1 items-center justify-center px-5 py-10">
      <div class="w-full max-w-md rounded-[2rem] bg-white/15 p-7 text-white shadow-2xl ring-1 ring-white/30 backdrop-blur-xl sm:p-9">
        <div class="text-center">
          <div class="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-white/20 ring-1 ring-white/40">
            <Leaf class="h-7 w-7" />
          </div>
          <h1 class="font-display text-[1.75rem] font-bold leading-tight drop-shadow sm:whitespace-nowrap sm:text-[2rem]">
            Desa Campaka Mulya
          </h1>
          <p class="mt-1.5 flex items-center justify-center gap-1.5 text-sm text-white/85">
            <MapPin class="h-4 w-4" /> Kabupaten Bandung
          </p>
          <p class="mt-4 text-sm font-semibold uppercase tracking-[0.18em] text-white/90">Login Admin Inventaris</p>
        </div>

        <form class="mt-7 space-y-4" @submit.prevent="handleSubmit">
          <div>
            <label for="username" class="mb-1.5 block text-sm font-medium text-white/90">Username</label>
            <input
              id="username"
              v-model="username"
              type="text"
              required
              autocomplete="username"
              placeholder="Masukkan username"
              class="w-full rounded-xl border border-white/40 bg-white/90 px-4 py-3 text-sm text-slate-900 placeholder:text-slate-400 focus:border-white focus:outline-none focus:ring-2 focus:ring-white/60"
            />
          </div>

          <div>
            <label for="password" class="mb-1.5 block text-sm font-medium text-white/90">Password</label>
            <div class="relative">
              <input
                id="password"
                v-model="password"
                :type="showPassword ? 'text' : 'password'"
                required
                autocomplete="current-password"
                placeholder="Masukkan password akun"
                class="w-full rounded-xl border border-white/40 bg-white/90 px-4 py-3 pr-11 text-sm text-slate-900 placeholder:text-slate-400 focus:border-white focus:outline-none focus:ring-2 focus:ring-white/60"
              />
              <button
                type="button"
                class="absolute inset-y-0 right-0 flex w-11 items-center justify-center text-slate-500"
                :aria-label="showPassword ? 'Sembunyikan password' : 'Tampilkan password'"
                @click="showPassword = !showPassword"
              >
                <EyeOff v-if="showPassword" class="h-4 w-4" />
                <Eye v-else class="h-4 w-4" />
              </button>
            </div>
          </div>

          <p v-if="errorMessage" class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700">
            {{ errorMessage }}
          </p>

          <BaseButton type="submit" block :loading="loading">
            {{ loading ? 'Memproses...' : 'Masuk ke Panel Admin' }}
          </BaseButton>
        </form>
      </div>
    </main>

    <!-- HP: di bawah kartu. Desktop: melayang di pojok kanan bawah. -->
    <div class="relative z-10 flex justify-center px-5 pb-6 lg:fixed lg:bottom-6 lg:right-6 lg:block lg:p-0">
      <PoweredByCard />
    </div>
  </div>
</template>
