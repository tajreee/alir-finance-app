<script setup lang="ts">
import { Monitor, Moon, Sun } from '@lucide/vue'
import { computed } from 'vue'

import { setShortcut, shortcut } from '@/shortcut'
import { type Theme, useTheme } from '@/theme'

const { chosen, computer, setTheme } = useTheme()
const choices = computed(() => [
  { value: 'light' as Theme, label: 'Light', icon: Sun, previews: ['light'] },
  { value: 'dark' as Theme, label: 'Dark', icon: Moon, previews: ['dark'] },
  { value: 'system' as Theme, label: 'Automatic', icon: Monitor, previews: ['light', 'dark'] },
])
</script>

<template>
  <h1>Settings</h1>
  <fieldset class="card">
    <legend class="visually-hidden">Appearance</legend>
    <h2 aria-hidden="true">Appearance</h2>
    <p>Choose how the app looks on this computer.</p>
    <div class="choices">
      <label v-for="choice in choices" :key="choice.value">
        <input type="radio" name="theme" class="visually-hidden" :value="choice.value" :checked="chosen === choice.value" @change="setTheme(choice.value)" />
        <span class="previews" aria-hidden="true">
          <span v-for="preview in choice.previews" :key="preview" class="preview" :style="{ colorScheme: preview }"><i class="panel" /><i class="lines" /></span>
        </span>
        <span class="label"><component :is="choice.icon" :size="18" aria-hidden="true" />{{ choice.label }}</span>
      </label>
    </div>
    <p>Automatic follows your computer, which is {{ computer }} at the moment.</p>
  </fieldset>
  <section class="card keys">
    <h2>Keyboard</h2>
    <label class="check"><input type="checkbox" :checked="shortcut" @change="setShortcut(($event.target as HTMLInputElement).checked)" />Press N on any page to add a transaction</label>
  </section>
  <p class="later">Your profile and categories come in step 4 of the frontend.</p>
</template>

<style scoped>
.card {
  max-width: 480px;
  margin: 22px 0 0;
  padding: 24px 28px;
  border: 0;
  border-radius: var(--radius-card);
  background: var(--surface);
  box-shadow: var(--shadow-card);
}
p {
  font-size: 0.8125rem;
  color: var(--ink-3);
}
.later {
  margin-top: 20px;
}
.choices {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 12px;
  margin-block: 18px;
}
.check {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: 10px;
  cursor: pointer;
}
.check input {
  width: 18px;
  height: 18px;
  margin: 0;
  accent-color: #17705a;
}
.choices label {
  display: grid;
  gap: 14px;
  padding: 12px;
  border-radius: 16px;
  background: var(--field);
  cursor: pointer;
}
.choices label:hover {
  background: var(--selected);
}
.choices label:has(:checked) {
  background: var(--selected);
  box-shadow: inset 0 0 0 2px var(--accent);
}
.choices label:has(:focus-visible) {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}
.previews {
  display: flex;
  height: 104px;
  overflow: hidden;
  border-radius: 10px;
}
/* color-scheme on the element makes light-dark() choose the colours of that theme. */
.preview {
  display: grid;
  flex: 1;
  grid-template-rows: 34px 1fr;
  gap: 6px;
  padding: 8px;
  background: light-dark(#eef2f0, #0c1614);
}
.preview i {
  border-radius: 5px;
}
.panel {
  background: linear-gradient(light-dark(#10503f, #14594a), light-dark(#0a2e28, #0b2c26));
}
.lines {
  background: light-dark(#fff, #14211e);
}
.label {
  display: flex;
  align-items: center;
  gap: 6px;
  font-weight: 600;
}
.label svg {
  flex: none;
  color: var(--ink-2);
}
:checked ~ .label svg {
  color: var(--accent);
}
@media (width < 480px) {
  .card {
    padding: 20px 16px;
  }
  .choices {
    gap: 8px;
  }
  .choices label {
    padding: 8px;
  }
  .label svg {
    display: none;
  }
}
</style>
