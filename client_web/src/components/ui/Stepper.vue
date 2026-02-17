<template>
  <div class="stepper">
    <div v-for="(s, i) in steps" :key="i" class="step" :class="{ active: current === i+1, done: i+1 < current }">
      <span>{{ i+1 }}</span>{{ s }}
      <div v-if="i < steps.length-1" class="line" :class="{ done: i+1 < current }"></div>
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{ steps: string[]; current: number }>()
</script>

<style scoped>
.stepper { display: grid; grid-auto-flow: column; align-items: center; gap: 10px; }
.step { display: inline-flex; align-items: center; gap: 8px; font-weight: 800; color: var(--text-muted); }
.step span { width: 26px; height: 26px; border-radius: 999px; display: grid; place-items: center; border: 2px solid var(--border); }
.step.active { color: var(--text); }
.step.active span { border-color: var(--primary-2); }
.step.done { color: var(--text); }
.step.done span { background: var(--primary); border-color: var(--primary); color: #fff; }
.line { width: 64px; height: 2px; background: var(--border); }
.line.done { background: var(--primary); }
</style>


