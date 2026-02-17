<template>
  <div class="sticky">
    <div class="sticky-inner container elev-card glass">
      <div class="left">
        <slot name="left" />
      </div>
      <div class="right">
        <slot name="right" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts"></script>

<style scoped>
.sticky { position: fixed; inset-inline: 0; bottom: 12px; z-index: 40; }
.sticky-inner { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 14px 18px; border-radius: 16px; border: 1px solid var(--border); background: color-mix(in srgb, var(--bg-elev) 80%, transparent); backdrop-filter: blur(12px); -webkit-backdrop-filter: blur(12px); }
.right { display: flex; gap: 12px; }
</style>


