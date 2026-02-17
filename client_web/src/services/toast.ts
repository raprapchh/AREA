import { reactive } from 'vue'

export type ToastType = 'success' | 'info' | 'error' | 'warning'

export interface ToastItem {
  id: number
  type: ToastType
  message: string
  timeout?: number
}

const state = reactive({
  toasts: [] as ToastItem[],
})

let nextId = 1

function remove(id: number) {
  const idx = state.toasts.findIndex(t => t.id === id)
  if (idx !== -1) state.toasts.splice(idx, 1)
}

function show(message: string, type: ToastType = 'info', duration = 3000) {
  const id = nextId++
  state.toasts.push({ id, type, message, timeout: duration })
  if (duration > 0) {
    setTimeout(() => remove(id), duration)
  }
  return id
}

export const toast = {
  state,
  remove,
  show,
  success(message: string, duration = 3000) {
    return show(message, 'success', duration)
  },
  info(message: string, duration = 3000) {
    return show(message, 'info', duration)
  },
  error(message: string, duration = 3000) {
    return show(message, 'error', duration)
  },
  warning(message: string, duration = 3000) {
    return show(message, 'warning', duration)
  },
}

export default toast
