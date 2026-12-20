<script setup>
import { ref } from 'vue'
import { ChevronUp } from 'lucide-vue-next'

// Kartu "Powered by" ala contoh dosen: logo Telkom University & Adaptive Network Lab,
// nama tim muncul saat kartu di-hover (desktop) atau tombol panah diketuk (HP).
// Logo membuka situs resmi masing-masing di tab baru.
const sites = [
  {
    name: 'Telkom University',
    url: 'https://telkomuniversity.ac.id/',
    domain: 'telkomuniversity.ac.id',
    logo: '/images/logo-telkom-university.webp',
  },
  {
    name: 'Adaptive Network Laboratory',
    url: 'https://adaptivenetworklab.org/',
    domain: 'adaptivenetworklab.org',
    logo: '/images/logo-adaptive-network-lab.png',
  },
]

const developers = [
  'Sheren Aulia Azahra',
  'Kevin Aldrik Jonathan Tandjongga',
  'Anggel Agustina Gultom',
]

const open = ref(false)
</script>

<template>
  <div
    class="group flex w-full max-w-sm flex-col rounded-3xl bg-white px-5 py-4 sm:px-6 shadow-xl ring-1 ring-black/5"
    @mouseleave="open = false"
  >
    <div class="flex w-full items-center gap-2 sm:gap-3">
      <span class="shrink-0 text-xs text-slate-500 sm:text-sm">Powered by</span>
      <a
        v-for="site in sites"
        :key="site.url"
        :href="site.url"
        target="_blank"
        rel="noopener noreferrer"
        :aria-label="`${site.name} (buka situs resmi)`"
        class="group/logo relative min-w-0 rounded-md transition-transform duration-200 hover:-translate-y-0.5 hover:scale-105 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-emerald-700"
      >
        <img :src="site.logo" :alt="site.name" class="h-7 w-auto object-contain sm:h-8" />
        <span
          aria-hidden="true"
          class="pointer-events-none absolute left-1/2 top-full mt-1.5 -translate-x-1/2 whitespace-nowrap rounded-lg bg-slate-900 px-2.5 py-1 text-xs font-medium text-white opacity-0 shadow-lg transition-opacity duration-200 group-hover/logo:opacity-100 group-focus-visible/logo:opacity-100"
        >
          {{ site.domain }}
        </span>
      </a>
      <button
        type="button"
        class="-my-2 -mr-2 ml-auto shrink-0 rounded-full p-2 text-slate-400 hover:text-slate-600 focus-visible:outline focus-visible:outline-2 focus-visible:outline-emerald-700"
        aria-label="Tampilkan nama pengembang"
        aria-controls="powered-by-developers"
        :aria-expanded="open"
        @click="open = !open"
      >
        <ChevronUp
          class="h-4 w-4 transition-transform duration-300"
          :class="open ? 'rotate-0' : 'rotate-180 group-has-[:focus-visible]:rotate-0 [@media(hover:hover)]:group-hover:rotate-0'"
        />
      </button>
    </div>

    <!-- Desktop: kartu menempel di bawah layar, jadi nama muncul di atas logo supaya logo tidak bergeser dari kursor. -->
    <div
      id="powered-by-developers"
      class="grid lg:order-first transition-[grid-template-rows,opacity] duration-300 ease-out"
      :class="open
        ? 'grid-rows-[1fr] opacity-100'
        : 'grid-rows-[0fr] opacity-0 group-has-[:focus-visible]:grid-rows-[1fr] group-has-[:focus-visible]:opacity-100 [@media(hover:hover)]:group-hover:grid-rows-[1fr] [@media(hover:hover)]:group-hover:opacity-100'"
    >
      <p class="overflow-hidden text-xs leading-relaxed text-slate-400">
        <span class="mt-3 block lg:mb-3 lg:mt-0">
          Developed by
          <span class="font-medium text-slate-600">{{ developers.join(', ') }}</span>
        </span>
      </p>
    </div>
  </div>
</template>
