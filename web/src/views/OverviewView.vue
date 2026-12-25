<script setup lang="ts">
import DarkPanel from '@/components/DarkPanel.vue'
import { useSession } from '@/stores/session'

const session = useSession()
</script>

<template>
  <h1>Welcome, {{ session.user?.displayName }}</h1>
  <DarkPanel class="panel">
    <h2>You are logged in</h2>
    <p>Accounts and transactions come next. After that, this page shows how much you can still spend.</p>
  </DarkPanel>
</template>

<style scoped>
.panel {
  display: flex;
  flex-direction: column;
  justify-content: center;
  min-height: 328px;
  margin-top: 22px;
}
h2 {
  font-size: 1.75rem;
  line-height: 1.35;
  letter-spacing: -0.02em;
}
p {
  max-width: 30rem;
  margin-top: 6px;
  font-size: 0.9375rem;
  line-height: 1.55;
  color: var(--on-panel-2);
}
</style>
