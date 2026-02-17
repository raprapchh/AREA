import React, { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react'
import { View, Text, StyleSheet, TouchableOpacity } from 'react-native'

export type ToastType = 'success' | 'info' | 'error' | 'warning'

export type ToastItem = {
  id: number
  type: ToastType
  message: string
  timeout?: number
}

type ToastContextType = {
  toasts: ToastItem[]
  show: (message: string, type?: ToastType, timeout?: number) => number
  success: (message: string, timeout?: number) => number
  info: (message: string, timeout?: number) => number
  error: (message: string, timeout?: number) => number
  warning: (message: string, timeout?: number) => number
  remove: (id: number) => void
}

const ToastContext = createContext<ToastContextType | undefined>(undefined)

export const useToast = () => {
  const ctx = useContext(ToastContext)
  if (!ctx) throw new Error('useToast must be used within ToastProvider')
  return ctx
}

let nextId = 1

export const ToastProvider: React.FC<React.PropsWithChildren> = ({ children }) => {
  const [toasts, setToasts] = useState<ToastItem[]>([])

  const remove = useCallback((id: number) => {
    setToasts((prev) => prev.filter((t) => t.id !== id))
  }, [])

  const show = useCallback((message: string, type: ToastType = 'info', timeout = 3000) => {
    const id = nextId++
    setToasts((prev) => [...prev, { id, type, message, timeout }])
    if (timeout > 0) {
      setTimeout(() => remove(id), timeout)
    }
    return id
  }, [remove])

  const value = useMemo<ToastContextType>(() => ({
    toasts,
    show,
    success: (m, t) => show(m, 'success', t),
    info: (m, t) => show(m, 'info', t),
    error: (m, t) => show(m, 'error', t),
    warning: (m, t) => show(m, 'warning', t),
    remove,
  }), [toasts, show, remove])

  return (
    <ToastContext.Provider value={value}>
      {children}
      <ToastContainer toasts={toasts} onClose={remove} />
    </ToastContext.Provider>
  )
}

const ToastContainer: React.FC<{ toasts: ToastItem[]; onClose: (id: number) => void }> = ({ toasts, onClose }) => {
  return (
    <View pointerEvents="box-none" style={styles.container}>
      {toasts.map((t) => (
        <ToastItemView key={t.id} toast={t} onClose={() => onClose(t.id)} />
      ))}
    </View>
  )
}

const ToastItemView: React.FC<{ toast: ToastItem; onClose: () => void }> = ({ toast, onClose }) => {
  const [ratio, setRatio] = useState(1)
  const rafRef = useRef<number | null>(null)

  useEffect(() => {
    if (!toast.timeout || toast.timeout <= 0) return
    const start = Date.now()
    const loop = () => {
      const elapsed = Date.now() - start
      const r = Math.max(0, 1 - elapsed / toast.timeout!)
      setRatio(r)
      if (r > 0) {
        rafRef.current = requestAnimationFrame(loop)
      } else if (rafRef.current) {
        cancelAnimationFrame(rafRef.current)
        rafRef.current = null
      }
    }
    rafRef.current = requestAnimationFrame(loop)
    return () => {
      if (rafRef.current) cancelAnimationFrame(rafRef.current)
      rafRef.current = null
    }
  }, [toast.timeout])

  const bg = toast.type === 'success' ? '#ecfdf5' : toast.type === 'error' ? '#fef2f2' : toast.type === 'warning' ? '#fffbeb' : '#f1f5f9'
  const border = toast.type === 'success' ? '#bbf7d0' : toast.type === 'error' ? '#fecaca' : toast.type === 'warning' ? '#fde68a' : '#e5e7eb'
  const text = toast.type === 'success' ? '#166534' : toast.type === 'error' ? '#991b1b' : toast.type === 'warning' ? '#92400e' : '#0f172a'
  const dot = toast.type === 'success' ? '#16a34a' : toast.type === 'error' ? '#dc2626' : toast.type === 'warning' ? '#f59e0b' : '#3b82f6'

  return (
    <View style={[styles.toast, { backgroundColor: bg, borderColor: border }]}> 
      <View style={[styles.dot, { backgroundColor: dot }]} />
      <Text style={[styles.msg, { color: text }]}>{toast.message}</Text>
      <TouchableOpacity onPress={onClose} hitSlop={{ top: 12, bottom: 12, left: 12, right: 12 }} style={styles.closeWrap}>
        <Text style={[styles.close, { color: text }]}>×</Text>
      </TouchableOpacity>
      {toast.timeout && toast.timeout > 0 ? (
        <View style={[styles.bar, { backgroundColor: dot, width: `${ratio * 100}%` }]} />
      ) : null}
    </View>
  )
}

const styles = StyleSheet.create({
  container: {
    position: 'absolute',
    top: 60,
    right: 12,
    width: '92%',
    maxWidth: 360,
    zIndex: 999,
  },
  toast: {
    borderRadius: 12,
    borderWidth: 1,
    paddingVertical: 12,
    paddingHorizontal: 14,
    marginBottom: 10,
    shadowColor: '#000',
    shadowOpacity: 0.05,
    shadowRadius: 6,
    shadowOffset: { width: 0, height: 4 },
    elevation: 2,
  },
  dot: { width: 10, height: 10, borderRadius: 999, position: 'absolute', left: 10, top: 12 },
  msg: { fontWeight: '800', paddingLeft: 22, paddingRight: 30 },
  closeWrap: { position: 'absolute', right: 8, top: 8 },
  close: { fontSize: 18, opacity: 0.8 },
  bar: { height: 3, borderRadius: 999, marginTop: 6 },
})

export default ToastProvider
