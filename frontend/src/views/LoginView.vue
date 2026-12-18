<script setup>
import { ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { ArrowLeft, Leaf, MapPin } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseInput from '@/components/ui/BaseInput.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const toast = useToastStore()

const username = ref('')
const password = ref('')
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
  <div class="flex min-h-screen">
    <!-- Panel foto desa -->
    <div class="relative hidden w-1/2 p-4 lg:block">
      <div class="relative h-full overflow-hidden rounded-[2rem] shadow-soft">
        <img
          src="/images/bukit-desa.jpg"
          alt="Panorama perbukitan di Kabupaten Bandung"
          class="absolute inset-0 h-full w-full object-cover object-center"
        />
        <div class="absolute inset-x-0 bottom-0 h-1/3 bg-gradient-to-t from-emerald-950/70 to-transparent" />
        <div class="absolute inset-x-0 bottom-0 p-10">
          <h2 class="font-display text-4xl font-bold text-white drop-shadow">Desa Campaka Mulya</h2>
          <p class="mt-1 flex items-center gap-1.5 text-sm font-medium text-white/90">
            <MapPin class="h-4 w-4" /> Kabupaten Bandung
          </p>
        </div>
      </div>
    </div>

    <!-- Form login -->
    <div class="flex w-full items-center justify-center px-5 py-10 lg:w-1/2">
      <div class="w-full max-w-md">
        <RouterLink
          to="/"
          class="inline-flex items-center gap-1.5 text-sm font-medium text-slate-500 hover:text-emerald-800"
        >
          <ArrowLeft class="h-4 w-4" />
          <span>Kembali ke Portal Warga</span>
        </RouterLink>

        <div class="mt-8 rounded-3xl bg-white p-7 shadow-soft sm:p-9">
          <div class="flex items-center gap-3">
            <div class="flex h-11 w-11 items-center justify-center rounded-full bg-emerald-700 text-white">
              <Leaf class="h-5 w-5" />
            </div>
            <h1 class="font-display text-2xl font-bold text-emerald-950">Login Admin</h1>
          </div>

          <form class="mt-7 space-y-4" @submit.prevent="handleSubmit">
            <BaseInput
              id="username"
              v-model="username"
              label="Username"
              required
              placeholder="Masukkan username"
            />

            <BaseInput
              id="password"
              v-model="password"
              type="password"
              label="Password"
              required
              placeholder="Masukkan password akun"
            />

            <p v-if="errorMessage" class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700">
              {{ errorMessage }}
            </p>

            <BaseButton type="submit" block :loading="loading">
              {{ loading ? 'Memproses...' : 'Masuk ke Panel Admin' }}
            </BaseButton>
          </form>
        </div>
      </div>
    </div>
  </div>
</template>
