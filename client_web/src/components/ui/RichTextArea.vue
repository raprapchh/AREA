<template>
  <div class="editor-card">
    <div class="toolbar">
      <button type="button" class="tbtn" @click="cmd('bold')"><strong>B</strong></button>
      <button type="button" class="tbtn" @click="cmd('italic')"><em>I</em></button>
      <button type="button" class="tbtn" @click="cmd('underline')"><u>U</u></button>
      <span class="spacer" />
      <button type="button" class="tbtn" @click="cmd('insertUnorderedList')">• List</button>
      <button type="button" class="tbtn" @click="cmd('insertOrderedList')">1. List</button>
    </div>
    <div class="editor-wrap">
      <div
        class="editor"
        contenteditable
        :data-placeholder="placeholder || 'Écris ton message...'"
        ref="ed"
        @input="onInput"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'

const props = defineProps<{ modelValue?: string; placeholder?: string }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: string): void }>()

const ed = ref<HTMLDivElement | null>(null)

onMounted(() => {
  if (ed.value) {
    ed.value.innerHTML = sanitize(props.modelValue || '')
  }
})

watch(() => props.modelValue, (v) => {
  if (ed.value && sanitize(ed.value.innerHTML) !== sanitize(v || '')) {
    ed.value.innerHTML = sanitize(v || '')
  }
})

function onInput() {
  if (!ed.value) return
  emit('update:modelValue', normalize(ed.value.innerHTML))
}

function cmd(command: string) {
  try { document.execCommand(command) } catch {}
  onInput()
}

function sanitize(html: string) {
  return (html || '').replace(/<script[\s\S]*?>[\s\S]*?<\/script>/gi, '')
}

function normalize(html: string) {
  return (html || '').replace(/(<br>\s*)+$/i, '').trim()
}
</script>

<style scoped>
.editor-card { border: 1px solid var(--border); border-radius: 12px; background: var(--bg-elev); box-shadow: var(--shadow); overflow: hidden; display: flex; flex-direction: column; height: 100%; }
.toolbar { display: flex; align-items: center; gap: 8px; padding: 8px 10px; border-bottom: 1px solid var(--border); background: color-mix(in srgb, var(--bg-elev) 80%, transparent); flex: 0 0 auto; }
.tbtn { appearance: none; border: 1px solid var(--border); background: var(--bg-elev); color: var(--text); padding: 6px 10px; border-radius: 10px; font-weight: 700; font-size: 12px; cursor: pointer; }
.tbtn:hover { filter: brightness(1.03); }
.spacer { flex: 1; }
.editor-wrap { flex: 1 1 auto; min-height: 0; overflow: auto; display: flex; }
.editor { flex: 1 1 auto; min-height: 100%; padding: 14px 16px; outline: none; line-height: 1.6; }
.editor:empty::before { content: attr(data-placeholder); color: var(--text-muted); }
</style>


