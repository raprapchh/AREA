<template>
  <button class="toggle btn ghost" type="button" :aria-label="label" @click="toggle">
    <span class="ico" aria-hidden="true">
      <svg viewBox="0 0 24 24" width="18" height="18">
        <g class="sun" :class="{ on: theme==='light' }">
          <circle cx="12" cy="12" r="4" />
          <g class="rays">
            <line x1="12" y1="2" x2="12" y2="4" />
            <line x1="12" y1="20" x2="12" y2="22" />
            <line x1="2" y1="12" x2="4" y2="12" />
            <line x1="20" y1="12" x2="22" y2="12" />
            <line x1="4.93" y1="4.93" x2="6.34" y2="6.34" />
            <line x1="17.66" y1="17.66" x2="19.07" y2="19.07" />
            <line x1="4.93" y1="19.07" x2="6.34" y2="17.66" />
            <line x1="17.66" y1="6.34" x2="19.07" y2="4.93" />
          </g>
        </g>
        <path class="moon" :class="{ on: theme==='dark' }" d="M 16 12 A 6 6 0 1 1 8 4 A 8 8 0 1 0 16 12 Z" />
      </svg>
    </span>
  </button>
  
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useTheme } from '../../composables/useTheme'

const { theme, toggle } = useTheme()
const label = computed(() => theme.value === 'light' ? 'Activer le mode sombre' : 'Activer le mode clair')
</script>

<style scoped>
.toggle { padding: 8px 10px; border-radius: 10px; }
.ico { display: inline-flex; }
svg { stroke: var(--text); fill: none; stroke-width: 1.5; transition: stroke .2s ease; }
.sun circle { fill: var(--primary-2); opacity: .9; transition: transform .3s ease, opacity .2s ease; transform-origin: center; }
.sun .rays line { stroke: var(--primary); stroke-linecap: round; opacity: .7; transition: opacity .2s ease; }
.sun:not(.on) circle { opacity: .35; transform: scale(.9); }
.sun:not(.on) .rays line { opacity: 0; }
.moon { fill: var(--text); opacity: .2; transition: transform .3s ease, opacity .2s ease; }
.moon.on { opacity: .95; transform: rotate(-20deg) scale(1.02); }
</style>
