<script setup>
import { RouterView } from 'vue-router'
import ToastContainer from '@/components/ui/ToastContainer.vue'
</script>

<template>
  <!-- Latar belakang foto alam Desa Campaka Mulya (diblur agar konten tetap mudah dibaca) -->
  <div aria-hidden="true" class="pointer-events-none fixed inset-0 -z-10 overflow-hidden print:hidden">
    <img
      src="/images/hero-desa.webp"
      alt=""
      class="h-full w-full scale-110 object-cover blur-md"
    />
    <div class="absolute inset-0 bg-cream/55" />
    <div class="absolute inset-0 bg-gradient-to-b from-emerald-950/10 via-transparent to-emerald-950/20" />
  </div>

  <RouterView />
  <ToastContainer />
</template>
