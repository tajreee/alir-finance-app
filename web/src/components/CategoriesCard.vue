<script setup lang="ts">
import { Archive, Pencil, Plus } from '@lucide/vue'
import { computed, ref } from 'vue'

import { ApiError } from '@/api/client'
import { type Category, updateCategory } from '@/api/ledger'
import BaseButton from '@/components/BaseButton.vue'
import CategoryDialog from '@/components/CategoryDialog.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'
import LookBadge from '@/components/LookBadge.vue'
import { monthOf, shortMonth, today } from '@/dates'
import { categoryLook } from '@/looks'
import { useTransactions } from '@/month'
import { useLedger } from '@/stores/ledger'
import { useSession } from '@/stores/session'

const ledger = useLedger()
const month = ref(monthOf(today(useSession().user!.timezone)))
const { transactions, state } = useTransactions(month)

const groups = computed(() =>
  [
    { title: 'Expenses', kind: 'EXPENSE' },
    { title: 'Income', kind: 'INCOME' },
  ].map((group) => ({ ...group, items: ledger.categories.filter((c) => c.kind === group.kind && !c.archived) })),
)
const archived = computed(() => ledger.categories.filter((c) => c.archived))
function used(category: Category): string {
  if (state.value !== 'ready') return ''
  const count = transactions.value.filter((t) => t.categoryId === category.id).length
  return `${count} ${count === 1 ? 'transaction' : 'transactions'} in ${shortMonth(month.value)}`
}

const editing = ref<Category | 'new'>()
const problem = ref('')
async function archive(category: Category, on: boolean) {
  problem.value = ''
  try {
    await updateCategory(category.id, { archived: on })
    void ledger.changed()
  } catch (error) {
    if (!(error instanceof ApiError)) throw error
    problem.value = error.message
  }
}
</script>

<template>
  <section class="card">
    <header><h2>Categories</h2><BaseButton kind="secondary" @click="editing = 'new'"><Plus :size="18" aria-hidden="true" />Add category</BaseButton></header>
    <ErrorMessage :message="problem" />
    <template v-for="group in groups" :key="group.kind">
      <h3>{{ group.title }}</h3>
      <ul>
        <li v-for="category in group.items" :key="category.id">
          <LookBadge :look="categoryLook(category)" :size="42" />
          <span><strong>{{ category.name }}</strong>{{ used(category) }}</span>
          <button type="button" :aria-label="`Rename ${category.name}`" title="Rename" @click="editing = category"><Pencil :size="18" aria-hidden="true" /></button>
          <button type="button" :aria-label="`Archive ${category.name}`" title="Archive" @click="archive(category, true)"><Archive :size="18" aria-hidden="true" /></button>
        </li>
      </ul>
    </template>
    <details v-if="archived.length">
      <summary>Archived ({{ archived.length }})</summary>
      <p>You cannot choose them for new transactions. A recurring rule that uses one is paused.</p>
      <ul><li v-for="category in archived" :key="category.id"><span><strong>{{ category.name }}</strong></span><BaseButton kind="secondary" :aria-label="`Use ${category.name} again`" @click="archive(category, false)">Use again</BaseButton></li></ul>
    </details>
  </section>
  <CategoryDialog v-if="editing" :category="editing === 'new' ? undefined : editing" @close="editing = undefined" />
</template>

<style scoped>
header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
h3 {
  margin: 14px 0 0;
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--ink-3);
}
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 68px;
}
li + li {
  border-top: 1px solid var(--rule);
}
li span:not(.badge) {
  flex: 1;
  min-width: 0;
  margin-left: 8px;
  font-size: 0.8125rem;
  color: var(--ink-3);
}
strong {
  display: block;
  font-size: 0.9375rem;
  font-weight: 600;
  overflow-wrap: anywhere;
  color: var(--ink);
}
li > button:not(.button) {
  display: grid;
  place-items: center;
  flex: none;
  width: 38px;
  height: 38px;
  border: 0;
  border-radius: 12px;
  background: var(--field);
  color: var(--ink-2);
}
li > button:not(.button):hover {
  background: var(--selected);
  color: var(--ink);
}
details {
  margin-top: 16px;
}
summary {
  width: fit-content;
  font-weight: 600;
  color: var(--ink-2);
  cursor: pointer;
}
details p {
  margin-top: 6px;
  font-size: 0.8125rem;
  color: var(--ink-3);
}
</style>
