<script setup>
defineProps({
  variant: {
    type: String,
    default: 'primary',
    validator: (v) => ['primary', 'secondary', 'outline', 'danger', 'ghost'].includes(v),
  },
  size: {
    type: String,
    default: 'md',
    validator: (v) => ['sm', 'md', 'lg'].includes(v),
  },
  type: {
    type: String,
    default: 'button',
  },
  disabled: Boolean,
  loading: Boolean,
  block: Boolean,
})

const variantClasses = {
  primary: 'bg-emerald-600 text-white hover:bg-emerald-700 border-transparent shadow-sm',
  secondary: 'bg-slate-900 text-white hover:bg-slate-800 border-transparent shadow-sm',
  outline: 'bg-white text-slate-700 border-slate-300 hover:bg-slate-50',
  danger: 'bg-red-600 text-white hover:bg-red-700 border-transparent shadow-sm',
  ghost: 'bg-transparent text-slate-600 hover:bg-slate-100 border-transparent',
}

const sizeClasses = {
  sm: 'px-3.5 py-1.5 text-xs rounded-full gap-1.5',
  md: 'px-5 py-2.5 text-sm rounded-full gap-2',
  lg: 'px-6 py-3 text-base rounded-full gap-2',
}
</script>

<template>
  <button
    :type="type"
    :disabled="disabled || loading"
    class="inline-flex items-center justify-center border font-semibold transition disabled:cursor-not-allowed disabled:opacity-55"
    :class="[variantClasses[variant], sizeClasses[size], block ? 'w-full' : '']"
  >
    <span
      v-if="loading"
      class="h-4 w-4 animate-spin rounded-full border-2 border-current border-t-transparent"
    />
    <slot />
  </button>
</template>
