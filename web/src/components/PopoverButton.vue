<script setup lang="ts">
import { useId, useTemplateRef } from 'vue'

defineOptions({ inheritAttrs: false }) // they belong to the button
defineProps<{ panel: string }>()
const emit = defineEmits<{ open: [] }>()

const id = useId()
const popover = useTemplateRef('popover')
defineExpose({ close: () => popover.value?.hidePopover() })
</script>

<!-- A button that opens a small panel. The browser closes it on Esc or a click elsewhere. -->
<template>
  <button type="button" v-bind="$attrs" :popovertarget="id"><slot name="button" /></button>
  <div :id ref="popover" popover class="popover" role="group" :aria-label="panel" @toggle="($event as ToggleEvent).newState === 'open' && emit('open')"><slot /></div>
</template>

<style scoped>
.popover {
  max-width: calc(100vw - 32px);
  padding: 18px;
  border: 0;
  border-radius: 20px;
  background: var(--surface);
  box-shadow: 0 24px 60px -10px rgb(4 18 15 / 45%);
  color: var(--ink);
}
/* Below its button. Browsers that cannot do this show it in the middle of the window. */
@supports (position-area: block-end) {
  .popover {
    inset: auto;
    margin: 10px 0;
    position-area: block-end span-all;
    position-try-fallbacks: block-end span-inline-end, block-end span-inline-start, flip-block;
  }
}
</style>
