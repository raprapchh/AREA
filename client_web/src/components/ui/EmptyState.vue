<template>
  <div class="empty">
    <div class="icon" v-if="$slots.icon">
      <slot name="icon" />
    </div>
    <h3 class="title"><slot name="title">Aucun élément</slot></h3>
    <p class="subtitle"><slot name="subtitle">Commencez par créer votre premier élément.</slot></p>
    <div class="actions"><slot name="actions" /></div>
  </div>
</template>

<script setup lang="ts"></script>

<style scoped>
.empty { text-align: center; padding: 40px 16px; color: var(--text-muted); }
.title { margin: 8px 0 4px; font-weight: 800; color: var(--text); }
.subtitle { margin: 0 0 16px; color: var(--text-muted); }
.actions { display: flex; gap: 8px; justify-content: center; }
</style>


