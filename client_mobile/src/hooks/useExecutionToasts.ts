import { useEffect, useRef } from 'react'
import { apiService } from '../services/api'
import { useToast } from '../toast/ToastContext'

type Exec = { id: string; message: string }

export function useExecutionToasts(intervalMs = 60000) {
  const { info } = useToast()
  const seenRef = useRef<Set<string>>(new Set())
  const timerRef = useRef<ReturnType<typeof setInterval> | null>(null)

  const check = async () => {
    try {
      const status = await apiService.getSystemStatus()
      const list: Exec[] = (status as any)?.recent_executions || []
      for (const e of list) {
        if (!seenRef.current.has(e.id)) {
          const raw = e.message || ''
          if (/^Timer/i.test(raw)) {
            const cleaned = raw.replace(/^Timer\s+(?:notification|event):\s*/i, '') || raw
            info(cleaned)
          }
          if (/^Weather\s+(?:alert|info)/i.test(raw) || /Weather condition met/i.test(raw) || /Alerte météo/i.test(raw) || /Info(?:s)? météo/i.test(raw)) {
            info(raw)
          }
          seenRef.current.add(e.id)
        }
      }
    } catch {}
  }

  useEffect(() => {
    check()
    timerRef.current = setInterval(check, intervalMs)
    return () => {
      if (timerRef.current) clearInterval(timerRef.current)
      timerRef.current = null
    }
  }, [intervalMs])
}
