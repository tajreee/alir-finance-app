<script setup lang="ts">
import { ref } from 'vue'
import { RouterView, useRouter } from 'vue-router'

import BaseButton from '@/components/BaseButton.vue'
import BrandMark from '@/components/BrandMark.vue'
import FullPageMessage from '@/components/FullPageMessage.vue'
import { useSession } from '@/stores/session'

const session = useSession()
const ready = ref(false)
void useRouter()
  .isReady()
  .finally(() => (ready.value = true))

const reload = () => window.location.reload()
</script>

<template>
  <div v-if="!ready" class="loading" role="status"><BrandMark /><span class="visually-hidden">is loading</span></div>
  <FullPageMessage v-else-if="session.unavailable" title="The server does not answer" text="Your data is safe. Please try again in a moment.">
    <BaseButton @click="reload">Try again</BaseButton>
  </FullPageMessage>
  <RouterView v-else />
</template>

<style scoped>
/* Only visible if it takes long. A short flash would be worse than nothing. */
.loading {
  display: grid;
  place-items: center;
  min-height: 100dvh;
  animation: appear 300ms 500ms both;
}
@keyframes appear {
  from {
    opacity: 0;
  }
}
</style>
