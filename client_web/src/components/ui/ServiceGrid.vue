<template>
  <div class="svc-grid">
    <button
      v-for="svc in services"
      :key="svc.id"
      class="svc-service-tile elev-card glass tilted-btn"
      :class="{ selected: svc.id === selectedId }"
      @click="$emit('select', svc.id)"
      @mousemove="(e) => handleMouseMove(e, svc.id)"
      @mouseenter="() => handleMouseEnter(svc.id)"
      @mouseleave="() => handleMouseLeave(svc.id)"
      :style="getTransformStyle(svc.id)"
    >
      <img
        class="svc-icon big"
        :src="resolveIcon(svc)"
        :alt="svc.display_name"
        @error="onImgError($event, svc)"
      />
      <div class="svc-title">{{ svc.display_name }}</div>
    </button>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import type { Service } from '../../services/api'

function resolveIcon(svc: Service): string {
  const url = (svc as any).icon_url as string | undefined
  const name = (svc.name || '').toLowerCase()
  if (url && /^https?:\/\//i.test(url)) return url
  if (url) {
    if (name === 'google_tasks' && url.startsWith('/icons/')) {
      return '/icons/google_task.png'
    }
    return url
  }
  const mapped = name === 'google_tasks' ? 'google_task' : name
  return `/icons/${mapped}.png`
}

function onImgError(e: Event, svc: Service) {
  const img = e.target as HTMLImageElement
  const stage = (img.dataset.stage || 'orig') as 'orig' | 'local' | 'cdn' | 'done'
  if (stage === 'orig') {
    img.dataset.stage = 'local'
    img.src = `/icons/${svc.name}.png`
    return
  }
  if (stage === 'local') {
    if (svc.name === 'google_tasks') {
      img.dataset.stage = 'cdn'
      img.src = 'https://static-00.iconduck.com/assets.00/google-tasks-icon-2048x2048-e90f8248.png'
      return
    }
  }
  img.dataset.stage = 'done'
}

defineProps<{ services: Service[]; selectedId?: string }>()
defineEmits<{ select: [id: string] }>()

const transforms = ref<Record<string, { rotateX: number; rotateY: number; scale: number }>>({})

function handleMouseMove(e: MouseEvent, id: string) {
  const btn = e.currentTarget as HTMLElement
  const rect = btn.getBoundingClientRect()
  const offsetX = e.clientX - rect.left - rect.width / 2
  const offsetY = e.clientY - rect.top - rect.height / 2
  
  const rotationX = (offsetY / (rect.height / 2)) * -8
  const rotationY = (offsetX / (rect.width / 2)) * 8
  
  transforms.value[id] = {
    rotateX: rotationX,
    rotateY: rotationY,
    scale: 1.05
  }
}

function handleMouseEnter(id: string) {
  transforms.value[id] = { ...transforms.value[id] || {}, scale: 1.05 }
}

function handleMouseLeave(id: string) {
  transforms.value[id] = { rotateX: 0, rotateY: 0, scale: 1 }
}

function getTransformStyle(id: string) {
  const t = transforms.value[id] || { rotateX: 0, rotateY: 0, scale: 1 }
  return {
    transform: `perspective(800px) rotateX(${t.rotateX}deg) rotateY(${t.rotateY}deg) scale(${t.scale})`
  }
}
</script>

<style scoped>
.svc-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 18px; }
.svc-service-tile { 
  display: grid; 
  place-items: center; 
  gap: 12px; 
  padding: 22px; 
  border: 1px solid var(--border); 
  border-radius: 16px; 
  cursor: pointer; 
  transition: border-color .2s ease, box-shadow .2s ease; 
  transform-style: preserve-3d;
  will-change: transform;
}
.svc-service-tile.tilted-btn {
  transition: transform 0.2s cubic-bezier(0.34, 1.56, 0.64, 1), border-color .2s ease, box-shadow .2s ease;
}
.svc-service-tile.selected { border-color: var(--primary-2); box-shadow: 0 0 0 4px color-mix(in srgb, var(--primary-2) 22%, transparent); }
.svc-icon.big { width: 42px; height: 42px; border-radius: 10px; }
.svc-title { font-weight: 900; color: var(--text); font-size: 15px; }
</style>
