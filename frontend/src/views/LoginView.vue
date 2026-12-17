<script setup>
import { ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { ArrowLeft, Lock } from 'lucide-vue-next'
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
const errorMessage = ref('')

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
  <div class="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-10">
    <div class="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-6 shadow-sm sm:p-8">
      <RouterLink
        to="/"
        class="inline-flex items-center gap-1.5 text-sm font-medium text-slate-500 hover:text-slate-800"
      >
        <ArrowLeft class="h-4 w-4" />
        <span>Kembali ke Portal Warga</span>
      </RouterLink>

      <div class="mt-6 flex items-center gap-3">
        <div class="flex h-10 w-10 items-center justify-center rounded-xl bg-emerald-600 text-white">
          <Lock class="h-5 w-5" />
        </div>
        <div>
          <h1 class="text-lg font-semibold text-slate-900">Login Admin Desa</h1>
          <p class="text-xs text-slate-500">Masuk untuk mengelola barang &amp; peminjaman warga</p>
        </div>
      </div>

      <form class="mt-6 space-y-4" @submit.prevent="handleSubmit">
        <BaseInput
          id="username"
          v-model="username"
          label="Username"
          required
          placeholder="Contoh: admin"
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
</template>
