<script setup lang="ts">
import type { AccountType } from '@/api/ledger'
import NotePaper from '@/components/NotePaper.vue'
import { ACCOUNT_TYPES } from '@/looks'
import { rupiah } from '@/money'

defineProps<{ name: string; type: AccountType; balance: number; color: string; savings?: boolean; text?: string }>()
</script>

<template>
  <NotePaper class="note" :color>
    <span class="name">{{ name }}</span>
    <span class="type">{{ ACCOUNT_TYPES[type].label }}<template v-if="savings">, savings</template></span>
    <span class="balance">{{ rupiah(balance) }}</span>
    <span class="text">{{ text }}</span>
  </NotePaper>
</template>

<style scoped>
.note {
  display: flex;
  flex-direction: column;
  min-height: 246px;
  padding: 22px 24px;
  text-align: left;
}
.name {
  overflow: hidden;
  font-size: 1.125rem;
  line-height: 1.45;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.type {
  font-size: 0.8125rem;
  opacity: 0.9;
}
.balance {
  margin-top: auto;
  font-size: clamp(1.375rem, 2.1vw, 1.875rem);
  line-height: 1.35;
  font-weight: 700;
  letter-spacing: -0.02em;
}
.text {
  min-height: 20px;
  margin-top: 6px;
  font-size: 0.8125rem;
  line-height: 20px;
  font-weight: 600;
}
</style>
