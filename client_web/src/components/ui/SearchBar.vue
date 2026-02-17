<template>
  <div class="search">
    <label :for="inputId" class="sr-only">{{ placeholder || 'Rechercher' }}</label>
    <span class="icon" aria-hidden="true">🔎</span>
    <input
      :id="inputId"
      class="input"
      type="search"
      :placeholder="placeholder || 'Search Applets or services'"
      v-model="model"
      :aria-label="placeholder || 'Rechercher'"
    />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
const props = defineProps<{ modelValue?: string; placeholder?: string }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: string): void }>()
const inputId = `search-${Math.random().toString(36).substr(2, 9)}`
const model = computed({
  get: () => props.modelValue ?? '',
  set: (v: string) => emit('update:modelValue', v)
})
</script>

<style scoped>
.search { display: grid; grid-template-columns: 24px 1fr; align-items: center; gap: 8px; padding: 10px 12px; border: 1px solid var(--border); border-radius: 12px; background: var(--bg-elev); box-shadow: var(--shadow); }
.icon { color: var(--text-muted); }
.input { border: none; outline: none; font-size: 15px; color: var(--text); background: transparent; }
.input::placeholder { color: var(--text-muted); }
</style>
