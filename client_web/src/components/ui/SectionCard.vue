<template>
  <section class="section">
    <header v-if="title || $slots.actions" class="section-header">
      <h2 v-if="title" class="section-title">{{ title }}</h2>
      <div class="section-actions">
        <slot name="actions" />
      </div>
    </header>
    <div class="section-body">
      <slot />
    </div>
    <footer v-if="$slots.footer" class="section-footer">
      <slot name="footer" />
    </footer>
  </section>
</template>

<script setup lang="ts">
defineProps<{ title?: string }>()
</script>

<style scoped>
.section { background: var(--bg-elev); border: 1px solid var(--border); border-radius: 12px; box-shadow: var(--shadow); transition: background .2s ease, border-color .2s ease, box-shadow .2s ease; }

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 18px 8px;
}

.section-title { margin: 0; font-size: 18px; font-weight: 800; color: var(--text); }

.section-actions { display: flex; gap: 8px; }

.section-body { padding: 12px 18px 18px; }

.section-footer { padding: 12px 18px 16px; border-top: 1px solid var(--border); }
</style>


