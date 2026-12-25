<script setup lang="ts">
import AccountForm from '@/components/AccountForm.vue'
import DarkPanel from '@/components/DarkPanel.vue'
import LookBadge from '@/components/LookBadge.vue'
import { categoryLook } from '@/looks'
import { useLedger } from '@/stores/ledger'

const ledger = useLedger()
const TIPS = [
  { name: 'Food', title: 'Record something you bought today', text: 'Press N on any page to start. Do it right after you pay, and it takes a moment.' },
  { name: 'Entertainment', title: 'Set a limit for one category', text: 'Start with the one that surprises you every month. You get an alert at 80%.' },
]
const example = (name: string) => categoryLook({ id: name, name, kind: 'EXPENSE', archived: false })
</script>

<!-- What a new user sees instead of an empty overview. -->
<template>
  <DarkPanel>
    <h2 class="question">Where is your money now?</h2>
    <p class="intro">Add one account to begin: a bank, an e-wallet, or the cash in your pocket. You can add more later.</p>
    <AccountForm class="form" />
  </DarkPanel>
  <h2 class="after">After that</h2>
  <div class="tips">
    <section v-for="tip in TIPS" :key="tip.name" class="card tip">
      <LookBadge :look="example(tip.name)" :size="48" />
      <div><h2>{{ tip.title }}</h2><p>{{ tip.text }}</p></div>
    </section>
  </div>
  <section class="card">
    <h2>Your categories are ready</h2>
    <p class="hint">You can rename or archive them later, in Settings.</p>
    <ul>
      <li v-for="category in ledger.categories" :key="category.id"><LookBadge :look="categoryLook(category)" :size="54" />{{ category.name }}</li>
    </ul>
  </section>
</template>

<style scoped>
.question {
  font-size: 1.75rem;
  line-height: 1.35;
  letter-spacing: -0.02em;
}
.intro {
  max-width: 31rem;
  margin: 4px 0 24px;
  line-height: 1.6;
  color: var(--on-panel-2);
}
/* The same form as in the dialog, but on the dark panel and with the card beside it. */
.form {
  --field: rgb(255 255 255 / 10%);
  --line: rgb(255 255 255 / 14%);
  --ink: #fff;
  --ink-2: #d5e8e0;
  --ink-3: #b5d6cb;
  --accent: #fff;
  --bad: #ffb4ab;
  --bad-line: #ff9a90;
  --bad-surface: rgb(0 0 0 / 30%);
  --button: #fff;
  position: relative;
  grid-template-columns: minmax(0, 480px) minmax(0, 400px);
  gap: 12px clamp(32px, 9vw, 160px);
}
.form :deep(> *) {
  grid-column: 1;
}
.form :deep(> .preview) {
  grid-row: 1 / span 6;
  grid-column: 2;
  align-self: center;
  min-height: 246px;
}
.form :deep(.primary) {
  color: #0f5241;
}
.form :deep(option) {
  background: #fff;
  color: #10201c;
}
.after {
  margin: 22px 0 12px;
}
.tips {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(340px, 100%), 1fr));
  gap: 24px;
  margin-bottom: 24px;
}
.tip {
  display: flex;
  gap: 20px;
  align-items: flex-start;
  padding-block: 26px;
}
.tip p {
  line-height: 1.55;
  color: var(--ink-2);
}
.hint {
  font-size: 0.8125rem;
  color: var(--ink-3);
}
ul {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(96px, 1fr));
  gap: 20px 8px;
  margin: 24px 0 8px;
  padding: 0;
  list-style: none;
}
li {
  display: grid;
  gap: 10px;
  justify-items: center;
  font-size: 0.8125rem;
  font-weight: 600;
  text-align: center;
  color: var(--ink-2);
}
@media (width < 1020px) {
  .form {
    grid-template-columns: minmax(0, 1fr);
  }
  .form :deep(> .preview) {
    grid-row: auto;
    grid-column: 1;
    min-height: 168px;
  }
}
</style>
