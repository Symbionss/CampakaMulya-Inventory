<script setup>
import { ref } from 'vue'
import { ChevronUp } from 'lucide-vue-next'

// Kartu "Powered by" ala contoh dosen: logo Telkom University & Adaptive Network Lab,
// nama tim muncul saat kartu di-hover (desktop) atau diketuk (HP).
const developers = [
  'Sheren Aulia Azahra',
  'Kevin Aldrik Jonathan Tandjongga',
  'Anggel Agustina Gultom',
]

const open = ref(false)
</script>

<template>
  <div
    class="group w-full max-w-sm rounded-3xl bg-white px-5 py-4 sm:px-6 shadow-xl ring-1 ring-black/5"
    @mouseleave="open = false"
  >
    <button
      type="button"
      class="flex w-full items-center gap-2 text-left sm:gap-3"
      aria-controls="powered-by-developers"
      :aria-expanded="open"
      @click="open = !open"
    >
      <span class="shrink-0 text-xs text-slate-500 sm:text-sm">Powered by</span>
      <img src="/images/logo-telkom-university.webp" alt="Telkom University" class="h-7 w-auto min-w-0 sm:h-8" />
      <img src="/images/logo-adaptive-network-lab.png" alt="Adaptive Network Laboratory" class="h-7 w-auto min-w-0 sm:h-8" />
      <ChevronUp
        class="ml-auto h-4 w-4 shrink-0 text-slate-400 transition-transform duration-300"
        :class="open ? 'rotate-0' : 'rotate-180 group-hover:rotate-0 group-focus-within:rotate-0'"
      />
    </button>

    <div
      id="powered-by-developers"
      class="grid transition-[grid-template-rows,opacity] duration-300 ease-out"
      :class="open
        ? 'grid-rows-[1fr] opacity-100'
        : 'grid-rows-[0fr] opacity-0 group-hover:grid-rows-[1fr] group-hover:opacity-100 group-focus-within:grid-rows-[1fr] group-focus-within:opacity-100'"
    >
      <p class="overflow-hidden text-xs leading-relaxed text-slate-400">
        <span class="mt-3 block">
          Developed by
          <span class="font-medium text-slate-600">{{ developers.join(', ') }}</span>
        </span>
      </p>
    </div>
  </div>
</template>
