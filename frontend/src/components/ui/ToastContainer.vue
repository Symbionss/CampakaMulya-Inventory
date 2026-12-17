<script setup>
import { CheckCircle2, AlertCircle, Info, X } from 'lucide-vue-next'
import { useToastStore } from '@/stores/toast'

const toast = useToastStore()

const cardStyles = {
  success: 'border-emerald-200 bg-emerald-50 text-emerald-900',
  error: 'border-red-200 bg-red-50 text-red-900',
  info: 'border-slate-200 bg-white text-slate-900',
}
</script>

<template>
  <div class="pointer-events-none fixed right-4 top-4 z-[60] flex w-[calc(100%-2rem)] max-w-sm flex-col gap-2">
    <div
      v-for="item in toast.items"
      :key="item.id"
      class="pointer-events-auto flex items-start gap-3 rounded-xl border p-3.5 shadow-lg transition"
      :class="cardStyles[item.type] || cardStyles.info"
    >
      <CheckCircle2 v-if="item.type === 'success'" class="mt-0.5 h-5 w-5 shrink-0 text-emerald-600" />
      <AlertCircle v-else-if="item.type === 'error'" class="mt-0.5 h-5 w-5 shrink-0 text-red-600" />
      <Info v-else class="mt-0.5 h-5 w-5 shrink-0 text-sky-600" />

      <div class="min-w-0 flex-1 text-sm">
        <p v-if="item.title" class="font-semibold">{{ item.title }}</p>
        <p class="text-xs leading-relaxed opacity-90 sm:text-sm">{{ item.message }}</p>
      </div>

      <button
        type="button"
        class="rounded p-1 opacity-60 hover:opacity-100"
        aria-label="Tutup notifikasi"
        @click="toast.remove(item.id)"
      >
        <X class="h-4 w-4" />
      </button>
    </div>
  </div>
</template>
