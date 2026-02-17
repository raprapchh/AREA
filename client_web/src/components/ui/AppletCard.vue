<template>
  <article 
    class="tile elev-card lift"
    @mousemove="handleMouseMove"
    @mouseenter="handleMouseEnter"
    @mouseleave="handleMouseLeave"
    :style="transformStyle"
    role="listitem"
    :aria-label="`AREA ${area.name}, statut: ${area.is_active ? 'actif' : 'inactif'}`"
  >
    <div class="header">
      <div class="title-row">
        <button 
          @click="$emit('favorite', area)"
          class="icon-star"
          :class="{ favorite: area.is_favorite }"
          :aria-label="area.is_favorite ? `Retirer ${area.name} des favoris` : `Ajouter ${area.name} aux favoris`"
          :title="area.is_favorite ? 'Retirer des favoris' : 'Ajouter aux favoris'"
        >
          {{ area.is_favorite ? '★' : '☆' }}
        </button>
        <h3 class="title">{{ area.name }}</h3>
      </div>
      <div 
        class="status" 
        :class="{ active: area.is_active }"
        role="status"
        :aria-label="`Statut: ${area.is_active ? 'actif' : 'inactif'}`"
      >
        {{ area.is_active ? 'Actif' : 'Inactif' }}
      </div>
    </div>
    
    <p v-if="area.description" class="description">
      {{ area.description }}
    </p>
    
    <div class="meta">
      <div class="meta-item">
        <span class="label">Action:</span>
        <span class="value">{{ area.action?.display_name || 'N/A' }}</span>
      </div>
      <div class="meta-item">
        <span class="label">Réaction:</span>
        <span class="value">{{ area.reaction?.display_name || 'N/A' }}</span>
      </div>
      <div class="meta-item">
        <span class="label">Déclenchements:</span>
        <span class="value">{{ area.trigger_count }}</span>
      </div>
    </div>
    
    <div class="actions" role="group" :aria-label="`Actions pour ${area.name}`">
      <button 
        @click="$emit('toggle', area)"
        class="action-btn"
        :class="{ active: area.is_active }"
        :aria-label="area.is_active ? `Désactiver ${area.name}` : `Activer ${area.name}`"
        :aria-pressed="area.is_active"
      >
        {{ area.is_active ? 'Désactiver' : 'Activer' }}
      </button>
      <button 
        @click="$emit('edit', area)"
        class="action-btn"
        :aria-label="`Modifier ${area.name}`"
      >
        Modifier
      </button>
      
      <button 
        @click="$emit('delete', area)"
        class="action-btn danger"
        :aria-label="`Supprimer ${area.name}`"
      >
        Supprimer
      </button>
      <button 
        @click="$emit('trigger', area)"
        class="action-btn trigger"
        :aria-label="`Tester ${area.name}`"
      >
        Tester
      </button>
    </div>
  </article>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import type { Area } from '../../services/api'

const props = defineProps<{ area: Area }>()

defineEmits<{
  trigger: [area: Area]
  toggle: [area: Area]
  'view-params': [area: Area]
  edit: [area: Area]
  favorite: [area: Area]
  delete: [area: Area]
}>()

const rotateX = ref(0)
const rotateY = ref(0)
const scale = ref(1)

const transformStyle = computed(() => ({
  transform: `perspective(800px) rotateX(${rotateX.value}deg) rotateY(${rotateY.value}deg) scale(${scale.value})`
}))

function handleMouseMove(e: MouseEvent) {
  const card = e.currentTarget as HTMLElement
  const rect = card.getBoundingClientRect()
  const offsetX = e.clientX - rect.left - rect.width / 2
  const offsetY = e.clientY - rect.top - rect.height / 2
  
  rotateX.value = (offsetY / (rect.height / 2)) * -6
  rotateY.value = (offsetX / (rect.width / 2)) * 6
}

function handleMouseEnter() {
  scale.value = 1.02
}

function handleMouseLeave() {
  rotateX.value = 0
  rotateY.value = 0
  scale.value = 1
}
</script>

<style scoped>
.tile { 
  border-radius: 14px; 
  padding: 18px; 
  color: var(--text); 
  min-height: 200px; 
  display: flex; 
  flex-direction: column; 
  justify-content: space-between; 
  transition: transform 0.2s cubic-bezier(0.34, 1.56, 0.64, 1), box-shadow .2s ease; 
  transform-style: preserve-3d;
  will-change: transform;
  overflow: hidden;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 12px;
}

.title-row {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: 1;
}

.icon-star { appearance: none; border: none; background: transparent; padding: 0 4px; font-size: 18px; line-height: 1; cursor: pointer; color: #9ca3af; }
.icon-star.favorite { color: #f59e0b; }

.title { 
  margin: 0; 
  font-weight: 900; 
  font-size: 18px; 
  line-height: 1.2; 
}

.status { padding: 4px 8px; border-radius: 999px; font-size: 10px; font-weight: 700; background: var(--muted); color: var(--text-muted); border: 1px solid var(--border); }

.status.active { background: var(--success-bg); border-color: var(--success-border); color: var(--success-text); }

.description { margin: 0 0 16px 0; font-size: 14px; color: var(--text-muted); line-height: 1.4; }

.meta { 
  display: flex; 
  flex-direction: column;
  gap: 6px;
  margin-bottom: 16px;
}

.meta-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 12px;
}

.label {
  font-weight: 600;
  opacity: 0.8;
}

.value {
  opacity: 0.9;
}

.actions { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 8px; align-items: stretch; grid-auto-rows: 36px; }
.action-btn { 
  display: inline-flex; 
  align-items: center; 
  justify-content: center; 
  white-space: nowrap; 
  width: 100%; 
  text-align: center; 
  padding-left: 10px; 
  padding-right: 10px; 
  height: 36px;
  min-width: 0;
}

.action-btn { padding: 8px 12px; border: 1px solid var(--border); border-radius: 8px; background: var(--bg-elev); color: var(--text); font-size: 12px; font-weight: 600; cursor: pointer; transition: background .2s ease, border-color .2s ease, filter .2s ease, color .2s ease; }

.action-btn:hover { background: var(--muted-2); }

.action-btn.active { background: var(--danger-bg); border-color: var(--danger-border); color: var(--danger-text); }

.action-btn.trigger { background: linear-gradient(135deg, var(--primary-2), var(--primary)); border-color: color-mix(in srgb, var(--primary) 50%, var(--primary-2)); color: #fff; }
.action-btn.danger { background: var(--danger-bg); border-color: var(--danger-border); color: var(--danger-text); }

.icon-info { appearance: none; border: none; background: transparent; padding: 2px; color: var(--text-muted); display: inline-flex; align-items: center; justify-content: center; }
.icon-info:hover { color: var(--text); }

/* Responsive Design */
@media (max-width: 768px) {
  .tile {
    padding: 14px;
    min-height: auto;
    border-radius: 12px;
  }
  
  .title {
    font-size: 16px;
  }
  
  .title-row {
    gap: 8px;
  }
  
  .description {
    font-size: 13px;
    margin-bottom: 12px;
  }
  
  .meta {
    margin-bottom: 12px;
    gap: 8px;
  }
  
  .meta-item {
    font-size: 11px;
  }
  
  .actions {
    flex-wrap: wrap;
    gap: 6px;
  }
  
  .action-btn {
    flex: 1;
    min-width: 0;
    padding: 8px 10px;
    font-size: 11px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  
  .status {
    padding: 3px 7px;
    font-size: 9px;
  }
  
  /* Désactiver les effets 3D sur mobile pour de meilleures performances */
  .tile {
    transform: none !important;
  }
}

@media (max-width: 480px) {
  .tile {
    padding: 12px;
  }
  
  .title {
    font-size: 15px;
  }
  
  .actions {
    flex-direction: column;
  }
  
  .action-btn {
    width: 100%;
    text-align: center;
  }
}
</style>
