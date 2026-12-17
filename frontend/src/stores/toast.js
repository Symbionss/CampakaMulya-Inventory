import { ref } from 'vue'
import { defineStore } from 'pinia'

let nextToastId = 1

export const useToastStore = defineStore('toast', () => {
  const items = ref([])

  function show({ title = '', message, type = 'info', duration = 4500 }) {
    const id = nextToastId++
    items.value.push({ id, title, message, type })
    if (duration > 0) {
      setTimeout(() => remove(id), duration)
    }
    return id
  }

  function success(message, title = 'Berhasil') {
    return show({ title, message, type: 'success' })
  }

  function error(message, title = 'Perhatian') {
    return show({ title, message, type: 'error', duration: 6000 })
  }

  function info(message, title = 'Informasi') {
    return show({ title, message, type: 'info' })
  }

  function remove(id) {
    items.value = items.value.filter((t) => t.id !== id)
  }

  return { items, show, success, error, info, remove }
})
