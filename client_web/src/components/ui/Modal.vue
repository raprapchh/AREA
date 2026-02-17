<template>
  <div 
    class="modal-overlay" 
    @click.self="$emit('close')"
    @keydown.esc="$emit('close')"
    role="dialog"
    aria-modal="true"
    :aria-labelledby="titleId"
  >
    <div class="modal-card elev-card glass" ref="modalRef">
      <header class="modal-head">
        <div class="modal-title" :id="titleId">
          <slot name="title" />
        </div>
        <div class="modal-left-actions">
          <slot name="header-left" />
        </div>
        <div class="modal-actions">
          <slot name="header-actions" />
          <button 
            class="btn ghost" 
            @click="$emit('close')"
            aria-label="Fermer la modale"
          >
            Fermer
          </button>
        </div>
      </header>
      <div v-if="$slots.search" class="modal-search">
        <slot name="search" />
      </div>
      <div class="modal-body">
        <slot />
      </div>
      <footer v-if="$slots.footer" class="modal-footer">
        <slot name="footer" />
      </footer>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { trapFocus, restoreFocus } from '../../utils/a11y'

const modalRef = ref<HTMLElement | null>(null)
const titleId = `modal-title-${Math.random().toString(36).substr(2, 9)}`
let previousActiveElement: HTMLElement | null = null
let cleanupFocusTrap: (() => void) | undefined

onMounted(() => {
  previousActiveElement = document.activeElement as HTMLElement
  
  if (modalRef.value) {
    const firstFocusable = modalRef.value.querySelector<HTMLElement>(
      'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])'
    )
    firstFocusable?.focus()
    
    cleanupFocusTrap = trapFocus(modalRef.value)
  }
  
  document.body.style.overflow = 'hidden'
})

onUnmounted(() => {
  cleanupFocusTrap?.()
  restoreFocus(previousActiveElement)
  document.body.style.overflow = ''
})
</script>

<style scoped>
.modal-overlay { position: fixed; inset: 0; z-index: 50; display: grid; place-items: center; padding: 20px; background: color-mix(in srgb, #000 45%, transparent); }
.modal-card { width: min(960px, 92vw); max-height: 84vh; overflow: hidden; border: 1px solid var(--border); border-radius: 16px; padding: 22px; background: var(--bg-elev); display: flex; flex-direction: column; }
.modal-head { display: flex; align-items: center; gap: 16px; margin-bottom: 12px; }
.modal-title :deep(h3) { margin: 0; font-size: 18px; font-weight: 900; }
.modal-left-actions { margin-left: 8px; }
.modal-actions { display: inline-flex; gap: 12px; margin-left: auto; }
.modal-search { margin: 14px 0 16px; }
.modal-body { display: flex; flex-direction: column; flex: 1 1 auto; min-height: 0; overflow: auto; }
.modal-footer { margin-top: 16px; display: flex; justify-content: flex-end; gap: 12px; border-top: 1px solid var(--border); padding-top: 14px; }
</style>


