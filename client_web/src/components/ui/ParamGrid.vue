<template>
  <div class="params full">
    <h3 v-if="title" class="params-title">{{ title }}</h3>
    <div class="params-grid">
      <div
        v-for="param in params"
        :key="param.name"
        class="param-field"
        :class="{
          'span-2': param.type === 'textarea' || param.type === 'text' || (param.name && param.name.toLowerCase().includes('body')),
          invalid: isInvalid(param),
        }"
      >
        <label>{{ param.description }}</label>
        <input
          v-if="param.type === 'string' || param.type === 'number'"
          :type="param.type === 'number' ? 'number' : 'text'"
          :placeholder="param.example"
          :min="param.min"
          :max="param.max"
          :step="param.type === 'number' ? 1 : undefined"
          v-model="model[param.name]"
          @input="onNumberInput($event, param)"
          @blur="onNumberBlur($event, param)"
          :class="['input', { invalid: isInvalid(param) }]"
          :required="param.required"
        />
        <input
          v-else-if="param.type === 'datetime'"
          type="datetime-local"
          v-model="model[param.name]"
          :class="['input', { invalid: isInvalid(param) }]"
          :required="param.required"
        />
        <div v-else-if="param.type === 'textarea' || param.type === 'text' || (param.name && param.name.toLowerCase().includes('body'))" :class="['textarea-wrap', { invalid: isInvalid(param) }]">
          <label class="sr-only">{{ param.description }}</label>
          <RichTextArea v-model="model[param.name]" :placeholder="param.example || 'Écris ton message...'" />
        </div>
        <select
          v-else-if="param.type === 'select'"
          v-model="model[param.name]"
          :class="['select', { invalid: isInvalid(param) }]"
          :required="param.required"
        >
          <option v-for="option in param.options" :key="option.value ?? option.label" :value="option.value ?? ''">
            {{ option.label }}
          </option>
        </select>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { isRef } from 'vue'
import RichTextArea from './RichTextArea.vue'
const props = defineProps<{ title?: string; params: any[]; model: any; showErrors?: boolean }>()
const model = isRef(props.model) ? props.model.value : props.model

function isFilled(v: any): boolean {
  if (v === null || v === undefined) return false
  if (typeof v === 'string') return v.trim().length > 0
  return true
}

function isInvalid(param: any): boolean {
  if (!props.showErrors) return false
  if (!param?.required) return false
  const v = model[param.name]
  return !isFilled(v)
}

function clampNumber(val: any, min?: number, max?: number): string | number {
  const digits = String(val ?? '').replace(/[^0-9]/g, '')
  if (digits === '') return ''
  let n = parseInt(digits, 10)
  if (typeof min === 'number') n = Math.max(min, n)
  if (typeof max === 'number') n = Math.min(max, n)
  return n
}

function onNumberInput(e: Event, param: any) {
  if (param?.type !== 'number') return
  const target = e.target as HTMLInputElement
  const clamped = clampNumber(target.value, param.min, param.max)
  model[param.name] = clamped
}

function onNumberBlur(e: Event, param: any) {
  if (param?.type !== 'number') return
  const target = e.target as HTMLInputElement
  const clamped = clampNumber(target.value, param.min, param.max)
  model[param.name] = clamped
}
</script>

<style scoped>
.params { margin-top: 12px; }
.params.full { display: flex; flex-direction: column; min-height: 0; }
.params-title { font-weight: 900; margin: 0 0 8px; color: var(--text); }
.params-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 18px 20px; align-items: start; min-height: 0; }
.param-field .input, .param-field .select, .param-field .textarea { width: 100%; }
.param-field .textarea { min-height: 160px; line-height: 1.5; padding: 14px 16px; border-radius: 12px; }
.param-field label { display: block; font-weight: 600; color: var(--text); font-size: 14px; margin-bottom: 6px; }
.param-field.span-2 { grid-column: 1 / -1; display: flex; flex-direction: column; }
.textarea-wrap { min-height: 0; display: block; }
.rich-area { border: 1px solid var(--border); border-radius: 12px; background: var(--bg-elev); box-shadow: var(--shadow); overflow: hidden; }
.sr-only { position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px; overflow: hidden; clip: rect(0, 0, 0, 0); border: 0; }
.input.invalid, .select.invalid { border-color: #ef4444; box-shadow: 0 0 0 3px rgba(239, 68, 68, 0.12); }
.textarea-wrap.invalid .editor-card { border-color: #ef4444; box-shadow: 0 0 0 3px rgba(239, 68, 68, 0.12); }
.param-field.invalid > label { color: #b91c1c; }
</style>
