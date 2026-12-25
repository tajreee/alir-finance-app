<script setup lang="ts">
import type { Transaction } from '@/api/ledger'
import LookBadge from '@/components/LookBadge.vue'
import { useDescribe } from '@/describe'
import { entry } from '@/entry'

defineProps<{ transaction: Transaction }>()
const { look, kind, title, accounts, amount } = useDescribe()
</script>

<!-- One line in a list. Opens the transaction. -->
<template>
  <button type="button" class="row" @click="entry = transaction">
    <LookBadge :look="look(transaction)" />
    <span class="what"><strong>{{ title(transaction) }}</strong><span>{{ transaction.description ? `${kind(transaction)} · ` : '' }}{{ accounts(transaction) }}</span></span>
    <span class="amount" :class="transaction.type.toLowerCase()">{{ amount(transaction) }}</span>
  </button>
</template>

<style scoped>
.row {
  display: flex;
  align-items: center;
  gap: 14px;
  width: calc(100% + 24px);
  min-height: 54px;
  margin-inline: -12px;
  padding: 6px 12px;
  border: 0;
  border-radius: 14px;
  background: none;
  text-align: left;
}
.row:hover {
  background: var(--field);
}
.what {
  display: grid;
  flex: 1;
  min-width: 0;
}
.what > * {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
strong {
  font-weight: 600;
}
.what span {
  font-size: 0.8125rem;
  color: var(--ink-3);
}
.amount {
  font-size: 0.9375rem;
  font-weight: 600;
  white-space: nowrap;
}
.income {
  font-weight: 700;
  color: var(--accent);
}
.transfer {
  color: var(--ink-2);
}
</style>
