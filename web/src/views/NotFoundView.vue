<script setup lang="ts">
import BaseButton from '@/components/BaseButton.vue'
import FullPageMessage from '@/components/FullPageMessage.vue'
</script>

<template>
  <FullPageMessage title="This page does not exist" text="The address may contain a typing mistake.">
    <BaseButton :to="{ name: 'overview' }">Go to the overview</BaseButton>
  </FullPageMessage>
</template>
