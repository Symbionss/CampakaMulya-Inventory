<script setup>
import BaseModal from './BaseModal.vue'
import BaseButton from './BaseButton.vue'

defineProps({
  open: Boolean,
  title: {
    type: String,
    default: 'Konfirmasi Tindakan',
  },
  message: {
    type: String,
    required: true,
  },
  confirmText: {
    type: String,
    default: 'Ya, Lanjutkan',
  },
  cancelText: {
    type: String,
    default: 'Batal',
  },
  danger: Boolean,
  loading: Boolean,
})

const emit = defineEmits(['close', 'confirm'])
</script>

<template>
  <BaseModal :open="open" :title="title" max-width="max-w-md" @close="emit('close')">
    <p class="text-sm leading-relaxed text-slate-600">{{ message }}</p>
    <slot />

    <template #footer>
      <div class="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
        <BaseButton variant="outline" :disabled="loading" @click="emit('close')">
          {{ cancelText }}
        </BaseButton>
        <BaseButton
          :variant="danger ? 'danger' : 'primary'"
          :loading="loading"
          @click="emit('confirm')"
        >
          {{ confirmText }}
        </BaseButton>
      </div>
    </template>
  </BaseModal>
</template>
