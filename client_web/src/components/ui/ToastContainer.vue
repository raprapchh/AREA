<template>
  <TransitionGroup name="fly" tag="div" class="toasts" :style="{ top }">
    <div v-for="t in toasts" :key="t.id" class="toast" :class="t.type">
      <div class="toast-icon">
        <svg v-if="t.type === 'success'" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
          <path fill-rule="evenodd" d="M2.25 12c0-5.385 4.365-9.75 9.75-9.75s9.75 4.365 9.75 9.75-4.365 9.75-9.75 9.75S2.25 17.385 2.25 12zm13.36-1.814a.75.75 0 10-1.22-.872l-3.236 4.53L9.53 12.22a.75.75 0 00-1.06 1.06l2.25 2.25a.75.75 0 001.14-.094l3.75-5.25z" clip-rule="evenodd" />
        </svg>
        <svg v-else-if="t.type === 'error'" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
          <path fill-rule="evenodd" d="M12 2.25c-5.385 0-9.75 4.365-9.75 9.75s4.365 9.75 9.75 9.75 9.75-4.365 9.75-9.75S17.385 2.25 12 2.25zm-1.72 6.97a.75.75 0 10-1.06 1.06L10.94 12l-1.72 1.72a.75.75 0 101.06 1.06L12 13.06l1.72 1.72a.75.75 0 101.06-1.06L13.06 12l1.72-1.72a.75.75 0 10-1.06-1.06L12 10.94l-1.72-1.72z" clip-rule="evenodd" />
        </svg>
        <svg v-else-if="t.type === 'warning'" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
          <path d="M12 2a1 1 0 01.894.553l9 18A1 1 0 0121 22H3a1 1 0 01-.894-1.447l9-18A1 1 0 0112 2zm0 5a1 1 0 00-1 1v6a1 1 0 102 0V8a1 1 0 00-1-1zm0 10a1.25 1.25 0 100 2.5A1.25 1.25 0 0012 17z"/>
        </svg>
        <svg v-else xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
          <path fill-rule="evenodd" d="M2.25 12c0-5.385 4.365-9.75 9.75-9.75s9.75 4.365 9.75 9.75-4.365 9.75-9.75 9.75S2.25 17.385 2.25 12zm8.706-1.442c1.146-.573 2.437.463 2.126 1.706l-.709 2.836.042-.02a.75.75 0 01.67 1.34l-.04.022c-1.147.573-2.438-.463-2.127-1.706l.71-2.836-.042.02a.75.75 0 11-.671-1.34l.041-.022zM12 9a.75.75 0 100-1.5.75.75 0 000 1.5z" clip-rule="evenodd" />
        </svg>
      </div>
      <span class="msg">{{ t.message }}</span>
      <button class="close" @click="remove(t.id)" aria-label="Fermer">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
          <path d="M6.28 5.22a.75.75 0 00-1.06 1.06L8.94 10l-3.72 3.72a.75.75 0 101.06 1.06L10 11.06l3.72 3.72a.75.75 0 101.06-1.06L11.06 10l3.72-3.72a.75.75 0 00-1.06-1.06L10 8.94 6.28 5.22z" />
        </svg>
      </button>
      <span v-if="t.timeout && t.timeout > 0" class="bar" :style="{ animationDuration: (t.timeout || 3000) + 'ms' }" />
    </div>
  </TransitionGroup>
</template>

<script setup lang="ts">
import toast from '../../services/toast'
import { computed, ref, onMounted, onBeforeUnmount } from 'vue'

const toasts = computed(() => toast.state.toasts)
const remove = (id: number) => toast.remove(id)

const top = ref('60px')
const computeTop = () => {
  try {
    const header = document.querySelector('.app-header') as HTMLElement | null
    if (header) {
      const rect = header.getBoundingClientRect()
      top.value = `${Math.max(rect.bottom + 34, 24)}px`
    } else {
      top.value = '60px'
    }
  } catch {
    top.value = '60px'
  }
}

onMounted(() => {
  computeTop()
  window.addEventListener('resize', computeTop)
  window.addEventListener('scroll', computeTop, { passive: true } as any)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', computeTop)
  window.removeEventListener('scroll', computeTop)
})
</script>

<style scoped>
.toasts {
  position: fixed; top: 24px; right: 16px; z-index: 1000;
  display: grid; gap: 12px; width: min(92vw, 400px);
  pointer-events: none;
}
.toast {
  display: grid; grid-template-columns: auto 1fr auto; gap: 12px; align-items: center;
  border-radius: 14px; padding: 14px 16px; border: 1px solid var(--border);
  background: var(--bg-elev); box-shadow: 0 10px 40px rgba(0, 0, 0, 0.12), 0 4px 12px rgba(0, 0, 0, 0.08);
  pointer-events: all; overflow: hidden;
  backdrop-filter: blur(10px);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}
.toast:hover {
  transform: translateY(-2px);
  box-shadow: 0 12px 48px rgba(0, 0, 0, 0.15), 0 6px 16px rgba(0, 0, 0, 0.1);
}

/* Toast Icons */
.toast-icon {
  width: 24px; height: 24px; flex-shrink: 0;
  display: flex; align-items: center; justify-content: center;
  border-radius: 50%;
}
.toast-icon svg {
  width: 20px; height: 20px;
}

/* Success Toast */
.toast.success {
  background: linear-gradient(135deg, rgba(16, 185, 129, 0.1) 0%, rgba(16, 185, 129, 0.05) 100%);
  border-color: rgba(16, 185, 129, 0.3);
  color: #065f46;
}
.toast.success .toast-icon {
  background: rgba(16, 185, 129, 0.15);
  color: #10b981;
}

/* Error Toast */
.toast.error {
  background: linear-gradient(135deg, rgba(239, 68, 68, 0.1) 0%, rgba(239, 68, 68, 0.05) 100%);
  border-color: rgba(239, 68, 68, 0.3);
  color: #991b1b;
}
.toast.error .toast-icon {
  background: rgba(239, 68, 68, 0.15);
  color: #ef4444;
}

/* Info Toast */
.toast.info {
  background: linear-gradient(135deg, rgba(59, 130, 246, 0.1) 0%, rgba(59, 130, 246, 0.05) 100%);
  border-color: rgba(59, 130, 246, 0.3);
  color: #1e40af;
}
.toast.info .toast-icon {
  background: rgba(59, 130, 246, 0.15);
  color: #3b82f6;
}

/* Message */
.toast .msg {
  font-weight: 600; font-size: 14px; line-height: 1.4;
}

/* Close Button */
.toast .close {
  background: transparent; border: none; color: inherit;
  cursor: pointer; padding: 4px; opacity: 0.5;
  border-radius: 6px; transition: all 0.2s ease;
  display: flex; align-items: center; justify-content: center;
  width: 24px; height: 24px;
}
.toast .close:hover {
  opacity: 1;
  background: rgba(0, 0, 0, 0.05);
}
.toast .close svg {
  width: 16px; height: 16px;
}

/* Progress bar */
.toast .bar {
  height: 3px; border-radius: 999px; display: block; grid-column: 1 / -1;
  opacity: 0.6; animation-name: shrink; animation-timing-function: linear;
  animation-fill-mode: forwards; margin-top: 8px;
}
.toast.success .bar { background: #10b981; }
.toast.error .bar { background: #ef4444; }
.toast.info .bar { background: #3b82f6; }
/* Warning Toast */
.toast.warning {
  background: linear-gradient(135deg, rgba(245, 158, 11, 0.1) 0%, rgba(245, 158, 11, 0.05) 100%);
  border-color: rgba(245, 158, 11, 0.3);
  color: #92400e;
}
.toast.warning .toast-icon {
  background: rgba(245, 158, 11, 0.15);
  color: #f59e0b;
}
.toast.warning .bar { background: #f59e0b; }
@keyframes shrink { from { width: 100%; } to { width: 0%; } }

/* Animations (transition-group) */
.fly-enter-from {
  opacity: 0;
  transform: translateX(100%) scale(0.95);
}
.fly-enter-active {
  transition: all 0.3s cubic-bezier(0.16, 1, 0.3, 1);
}
.fly-leave-to {
  opacity: 0;
  transform: translateX(100%) scale(0.95);
}
.fly-leave-active {
  transition: all 0.2s cubic-bezier(0.4, 0, 1, 1);
  position: absolute;
}

/* Responsive */
@media (max-width: 640px) {
  .toasts {
    left: 12px;
    right: 12px;
    width: auto;
  }
}
</style>
