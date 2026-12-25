<script setup lang="ts">
import { ChevronDown, Eye, EyeOff, TriangleAlert } from '@lucide/vue'
import { type Component, computed, ref } from 'vue'

import AmountInput from '@/components/AmountInput.vue'
import { shortDate } from '@/dates'

defineOptions({ inheritAttrs: false }) // attributes such as autocomplete belong to the input, not to the box

const props = defineProps<{
  label: string
  /** Also the id, so that password managers recognise the field. */
  name: string
  type?: 'text' | 'email' | 'password' | 'date' | 'amount' | 'select'
  icon?: Component
  hint?: string
  error?: string
}>()
const value = defineModel<string>({ required: true })

const visible = ref(false)
const describedBy = computed(() => [props.error && `${props.name}-error`, props.hint && `${props.name}-hint`].filter(Boolean).join(' ') || undefined)
</script>

<template>
  <div>
    <div class="box" :class="{ invalid: error, 'has-icon': icon }">
      <component :is="icon" v-if="icon" class="icon" :size="20" aria-hidden="true" />
      <label :for="name">{{ label }}</label>
      <select v-if="type === 'select'" :id="name" v-model="value" v-bind="$attrs" :name :aria-invalid="!!error" :aria-describedby="describedBy">
        <slot />
      </select>
      <span v-else-if="type === 'amount'" class="amount"><span aria-hidden="true">Rp</span><AmountInput :id="name" v-model="value" v-bind="$attrs" :name :aria-invalid="!!error" :aria-describedby="describedBy" /></span>
      <input
        v-else
        :id="name"
        v-model="value"
        v-bind="$attrs"
        :name
        :type="type === 'password' && visible ? 'text' : (type ?? 'text')"
        :aria-invalid="!!error"
        :aria-describedby="describedBy"
      />
      <!-- The browser may write 06/05/2026, which can be May or June. So its text only shows while you type. -->
      <span v-if="type === 'date' && (value || $attrs.placeholder)" class="date" :class="{ none: !value }" aria-hidden="true">{{ value ? shortDate(value) : $attrs.placeholder }}</span>
      <ChevronDown v-if="type === 'select'" class="chevron" :size="18" aria-hidden="true" />
      <button v-if="type === 'password'" type="button" class="show" aria-label="Show password" :aria-pressed="visible" :aria-controls="name" @click="visible = !visible">
        <component :is="visible ? EyeOff : Eye" :size="20" aria-hidden="true" />
      </button>
    </div>
    <p v-if="error" :id="`${name}-error`" class="error"><TriangleAlert :size="16" aria-hidden="true" />{{ error }}</p>
    <p v-if="hint" :id="`${name}-hint`" class="hint">{{ hint }}</p>
  </div>
</template>

<style scoped>
.box {
  position: relative;
  border-radius: var(--radius-field);
  background: var(--field);
  box-shadow: inset 0 0 0 1px var(--line);
}
.box:focus-within {
  box-shadow: inset 0 0 0 2px var(--accent);
}
.box.invalid {
  box-shadow: inset 0 0 0 2px var(--bad-line);
}
label {
  position: absolute;
  top: 12px;
  left: 18px;
  font-size: 0.75rem;
  line-height: 1.5;
  font-weight: 600;
  color: var(--ink-3);
  pointer-events: none;
}
input,
select {
  width: 100%;
  height: 68px;
  padding: 28px 18px 8px;
  border: 0;
  border-radius: inherit;
  background: none;
  font-size: 1rem;
  font-weight: 600;
  appearance: none;
}
/* The box shows the focus. The button inside it has its own ring. */
input:focus-visible,
select:focus-visible {
  outline: none;
}
input[type='password'],
input[name='password'] {
  padding-right: 60px;
}
select {
  padding-right: 48px;
  text-overflow: ellipsis;
  cursor: pointer;
}
option,
optgroup {
  background: var(--raised);
  color: var(--ink);
}
/* Keep our colours when the browser fills in the field. */
input:autofill {
  box-shadow: inset 0 0 0 100px var(--field);
  -webkit-text-fill-color: var(--ink);
  background-clip: text;
}
.has-icon label,
.has-icon input,
.has-icon select {
  margin-left: 30px;
}
.has-icon input,
.has-icon select {
  width: calc(100% - 30px);
}
.icon {
  position: absolute;
  top: 24px;
  left: 16px;
  color: var(--ink-2);
  pointer-events: none;
}
input::placeholder {
  font-weight: 400;
  color: var(--ink-3);
}
.date {
  position: absolute;
  top: 28px;
  left: 18px;
  font-size: 1rem;
  line-height: 32px;
  font-weight: 600;
  pointer-events: none;
}
.date.none {
  font-weight: 400;
  color: var(--ink-3);
}
.has-icon .date {
  left: 48px;
}
input[type='date'] {
  padding-right: 12px;
}
input[type='date']:not(:focus):has(+ .date) {
  color: transparent;
}
input[type='date']:focus + .date {
  display: none;
}
.amount {
  display: flex;
  font-size: 1rem;
  font-weight: 600;
}
.amount span {
  padding: 28px 0 8px 18px;
  line-height: 32px;
}
.amount input {
  padding-left: 6px;
}
.chevron {
  position: absolute;
  top: 25px;
  right: 18px;
  color: var(--ink-2);
  pointer-events: none;
}
.show {
  position: absolute;
  top: 12px;
  right: 8px;
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  border: 0;
  border-radius: 10px;
  background: none;
  color: var(--ink-2);
}
.show:hover {
  color: var(--ink);
}
.error,
.hint {
  padding: 6px 18px 0;
  font-size: 0.8125rem;
}
.error {
  display: flex;
  gap: 6px;
  font-weight: 600;
  color: var(--bad);
}
.error svg {
  flex: none;
  margin-top: 1px;
}
.hint {
  font-size: 0.75rem;
  color: var(--ink-3);
}
</style>
