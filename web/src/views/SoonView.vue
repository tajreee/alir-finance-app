<script setup lang="ts">
import { useRoute } from 'vue-router'

const route = useRoute()
</script>

<!-- Stands in for the pages that are not built yet. -->
<template>
  <h1>{{ route.meta.title }}</h1>
  <p>This page is not built yet. It comes in step {{ route.meta.step }} of the frontend.</p>
</template>

<style scoped>
p {
  margin-top: 8px;
  color: var(--ink-2);
}
</style>
