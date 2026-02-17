<template>
  <article class="service elev-card lift" @click="handleClick">
    <div class="center">
      <div class="icon">
        <img
          v-if="showImage"
          :src="resolveIcon(service)"
          :alt="service.display_name"
          @error="onImgError"
        />
        <div v-else class="mark">{{ initials }}</div>
      </div>
      <h3 class="name">{{ service.display_name }}</h3>
      <p class="description">{{ service.description }}</p>
      <button v-if="!props.hideCtas && !isConnected" class="subscribe-btn" @click.stop="handleSubscribe">
        {{ oauth ? 'Connecter' : 'Connecter' }}
      </button>
      <div v-else-if="!props.hideCtas">
        <template v-if="oauth">
          <button v-if="canDisconnect" class="unsubscribe-btn" @click.stop="handleUnsubscribe">
            Déconnecter
          </button>
          <p v-else class="connected-text">Connecté</p>
        </template>
        <template v-else>
          <button class="unsubscribe-btn" @click.stop="handleUnsubscribe">
            Déconnecter
          </button>
        </template>
      </div>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Service } from '../../services/api'

const props = defineProps<{ 
  service: Service
  oauth?: boolean
  isConnected?: boolean
  canDisconnect?: boolean
  hideCtas?: boolean
}>()

const emit = defineEmits<{
  subscribe: [serviceId: string]
  unsubscribe: [serviceId: string]
}>()

const initials = computed(() => {
  return props.service.display_name
    .split(' ')
    .map(word => word.charAt(0))
    .join('')
    .toUpperCase()
    .slice(0, 2)
})

const showImage = ref(true)
const onImgError = (e?: Event) => {
  const img = e?.target as HTMLImageElement | undefined
  if (img) {
    const name = props.service.name
    const stage = (img.dataset.stage || 'orig') as 'orig' | 'local' | 'cdn' | 'done'
    if (stage === 'orig') {
      img.dataset.stage = 'local'
      const mapped = name === 'google_tasks' ? 'google_task' : name
      img.src = `/icons/${mapped}.png`
      return
    }
    if (stage === 'local') {
      if (name === 'google_tasks') {
        img.dataset.stage = 'cdn'
        img.src = 'https://static-00.iconduck.com/assets.00/google-tasks-icon-2048x2048-e90f8248.png'
        return
      }
    }
  }
  showImage.value = false
}

const resolveIcon = (svc: Service): string => {
  const url = (svc as any).icon_url as string | undefined
  const name = (svc.name || '').toLowerCase()
  if (url && /^https?:\/\//i.test(url)) return url
  if (url) {
    if (name === 'google_tasks' && url.startsWith('/icons/')) return '/icons/google_task.png'
    return url
  }
  const mapped = name === 'google_tasks' ? 'google_task' : name
  return `/icons/${mapped}.png`
}

const handleClick = () => {
}

const handleSubscribe = () => {
  emit('subscribe', props.service.id)
}

const handleUnsubscribe = () => {
  emit('unsubscribe', props.service.id)
}
</script>

<style scoped>

.service { border-radius: 14px; min-height: 160px; display: grid; place-items: center; color: var(--text); cursor: pointer; transition: transform .2s ease, box-shadow .2s ease, border-color .2s ease; }

.center { 
  text-align: center; 
  padding: 16px;
}

.icon {
  margin-bottom: 10px;
}

.icon img { width: 36px; height: 36px; border-radius: 10px; }

.mark { width: 52px; height: 52px; border-radius: 999px; background: var(--muted); border: 1px solid var(--border); display: grid; place-items: center; font-weight: 900; color: var(--text-muted); margin: 0 auto 10px; }

.name { 
  margin: 0 0 8px 0; 
  font-weight: 900; 
  font-size: 16px;
}

.description { margin: 0 0 12px 0; font-size: 12px; color: var(--text-muted); line-height: 1.4; white-space: normal; overflow: visible; }

.subscribe-btn { background: linear-gradient(135deg, var(--primary-2), var(--primary)); border: 1px solid color-mix(in srgb, var(--primary) 50%, var(--primary-2)); color: white; padding: 8px 16px; border-radius: 10px; font-size: 12px; font-weight: 700; cursor: pointer; transition: filter .2s ease; }
.subscribe-btn:hover { filter: brightness(.97); }

.connected-text { color: var(--success-text, green); font-size: 12px; font-weight: 700; margin: 0; }

.unsubscribe-btn { background: transparent; border: 1px solid var(--danger-border, #d33); color: var(--danger-text, #d33); padding: 8px 16px; border-radius: 10px; font-size: 12px; font-weight: 700; cursor: pointer; transition: background-color .2s ease; }
.unsubscribe-btn:hover { background: color-mix(in srgb, var(--danger-border, #d33) 8%, transparent); }
</style>
