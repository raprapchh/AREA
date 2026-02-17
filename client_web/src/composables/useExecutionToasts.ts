import { onMounted, onUnmounted, ref } from 'vue'
import { apiService, type AreaExecution } from '../services/api'
import { toast } from '../services/toast'

function loadSeen(): Set<string> {
  try {
    const raw = localStorage.getItem('seen_executions')
    if (!raw) return new Set()
    const arr = JSON.parse(raw)
    return new Set(Array.isArray(arr) ? arr : [])
  } catch { return new Set() }
}

function saveSeen(set: Set<string>) {
  const arr = Array.from(set).slice(-200)
  localStorage.setItem('seen_executions', JSON.stringify(arr))
}

export function useExecutionToasts(intervalMs = 60000) {
  const seen = ref<Set<string>>(loadSeen())
  let timer: number | undefined

  const check = async () => {
    try {
      const status = await apiService.getSystemStatus()
      const list: AreaExecution[] = status.recent_executions || []
      for (const exec of list) {
        if (!seen.value.has(exec.id)) {
          const msg = exec.message || ''
          if (/^Timer/i.test(msg)) {
            toast.info(msg)
          }
          if (/^Weather\s+(alert|info)/i.test(msg) || /Weather condition met/i.test(msg) || /Alerte météo/i.test(msg) || /Infos météo/i.test(msg)) {
            toast.info(msg)
          }
          seen.value.add(exec.id)
        }
      }
      saveSeen(seen.value)
    } catch {
    }
  }

  const start = () => {
    stop()
    check()
    timer = window.setInterval(check, intervalMs)
  }
  const stop = () => {
    if (timer) {
      window.clearInterval(timer)
      timer = undefined
    }
  }

  onMounted(start)
  onUnmounted(stop)

  return { start, stop }
}
