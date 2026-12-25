<script setup lang="ts">
import { computed } from 'vue'

import BaseButton from '@/components/BaseButton.vue'
import DarkPanel from '@/components/DarkPanel.vue'
import { rupiah } from '@/money'
import { useLedger } from '@/stores/ledger'
import { useSession } from '@/stores/session'

const session = useSession()
const ledger = useLedger()
const isNew = computed(() => ledger.state === 'ready' && !ledger.accounts.length)
</script>

<template>
  <header class="page-head"><h1>Welcome, {{ session.user?.displayName }}</h1></header>
  <DarkPanel class="panel">
    <template v-if="isNew">
      <h2>Where is your money now?</h2>
      <p>Add one account to begin: a bank, an e-wallet, or the cash in your pocket. You can add more later.</p>
      <BaseButton kind="secondary" :to="{ name: 'accounts', query: { add: 'yes' } }">Add an account</BaseButton>
    </template>
    <template v-else-if="ledger.accounts.length">
      <p>Net worth</p>
      <h2>{{ rupiah(ledger.netWorth) }}</h2>
      <p>What you can still spend, your limits and your categories come to this page in step 3.</p>
      <BaseButton kind="secondary" :to="{ name: 'transactions' }">Go to your transactions</BaseButton>
    </template>
    <template v-else-if="ledger.state === 'failed'">
      <h2>We could not load your accounts</h2>
      <p>Your data is safe. Please try again in a moment.</p>
      <BaseButton kind="secondary" @click="ledger.load">Try again</BaseButton>
    </template>
    <div v-else role="status">
      <template v-if="ledger.preparing">
        <h2>We are preparing your account</h2>
        <p>This takes a few seconds, and only the first time.</p>
      </template>
      <p v-else class="loading">Loading…</p>
    </div>
  </DarkPanel>
</template>

<style scoped>
.panel {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  justify-content: center;
  min-height: 328px;
}
h2 {
  font-size: clamp(1.75rem, 3.4vw, 2.75rem);
  line-height: 1.3;
  letter-spacing: -0.03em;
}
p {
  max-width: 32rem;
  font-size: 0.9375rem;
  line-height: 1.55;
  color: var(--on-panel-2);
}
h2 + p {
  margin-top: 6px;
}
.button {
  margin-top: 24px;
}
/* Only if it takes long: a short flash is worse than nothing. */
.loading {
  animation: appear 200ms 400ms both;
}
@keyframes appear {
  from {
    opacity: 0;
  }
}
</style>
