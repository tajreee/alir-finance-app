<script lang="ts">
import { rosette } from '@/guilloche'

const FLOWER = rosette(120, { lines: 14, petals: 8, depth: 0.32, middle: 0.6 })
const GAP = 6
// In pixels. A smaller tile has no room for its name and its amount.
const NARROWEST = 100
const LOWEST = 60
</script>

<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { RouterLink } from 'vue-router'

import type { Budget } from '@/api/budgets'
import { categoryLook, type Look } from '@/looks'
import { rupiah } from '@/money'
import { type Tile, treemap } from '@/overview'
import { useSize } from '@/size'
import { useLedger } from '@/stores/ledger'

const props = defineProps<{ month: string; spent: Map<string, number>; budgets: Budget[] }>()

interface Part {
  id: string
  name: string
  look: Look
  amount: number
  share: number
  budget?: Budget
}

const ledger = useLedger()
const box = useTemplateRef('box')
const size = useSize(box)

const all = computed<Part[]>(() => {
  const total = [...props.spent.values()].reduce((sum, amount) => sum + amount, 0)
  return [...props.spent].sort((a, b) => b[1] - a[1]).map(([id, amount]) => {
    const category = ledger.category(id)
    return { id, name: category?.name ?? 'Unknown', look: categoryLook(category), amount, share: amount / total, budget: props.budgets.find((b) => b.categoryId === id) }
  })
})

/** The largest categories, and the rest as one. */
function group(count: number): Part[] {
  const small = all.value.slice(count)
  if (small.length < 2) return all.value
  const sum = (key: 'amount' | 'share') => small.reduce((total, part) => total + part[key], 0)
  const rest = { id: '', name: `${small.length} others`, look: categoryLook(undefined), amount: sum('amount'), share: sum('share') }
  return [...all.value.slice(0, count), rest].sort((a, b) => b.amount - a.amount) // together they may be more than some of the large ones
}
/** As many categories as there is room for. */
const tiles = computed(() => {
  for (let count = all.value.length; ; count--) {
    const result = treemap(group(count).map((part) => ({ item: part, value: part.amount })), size.width + GAP, size.height + GAP)
    if (count <= 1 || result.every((t) => t.width - GAP >= NARROWEST && t.height - GAP >= LOWEST)) return result
  }
})

const place = (t: Tile<Part>) => ({ left: `${t.x}px`, top: `${t.y}px`, width: `${t.width - GAP}px`, height: `${t.height - GAP}px`, '--c': t.item.look.color })
const target = (part: Part) => ({ name: 'transactions', query: { month: props.month, ...(part.id && { category: part.id }) } })
const more = (part: Part) => (part.budget ? [`${part.budget.percent}%`, `of ${rupiah(part.budget.limit)}`, 'used'] : [`${Math.round(part.share * 100)}%`, 'of all', 'of all'])
</script>

<!-- Larger tiles are larger expenses. The bar shows how much of the limit is used. -->
<template>
  <div ref="box" class="tiles" role="list">
    <div v-for="tile in tiles" :key="tile.item.id" class="tile" role="listitem" :style="place(tile)">
      <RouterLink :to="target(tile.item)" :title="`${tile.item.name}: ${rupiah(tile.item.amount)}, ${more(tile.item).slice(0, 2).join(' ')}`">
        <svg viewBox="-130 -130 260 260" aria-hidden="true"><path :d="FLOWER" /></svg>
        <span class="name"><component :is="tile.item.look.icon" :size="18" aria-hidden="true" /><span>{{ tile.item.name }}</span></span>
        <strong>{{ rupiah(tile.item.amount) }}</strong>
        <span class="more">{{ more(tile.item)[0] }} <span class="long">{{ more(tile.item)[1] }}</span><span class="short" aria-hidden="true">{{ more(tile.item)[2] }}</span></span>
        <span v-if="tile.item.budget" class="bar" aria-hidden="true"><i :style="{ width: `${Math.min(100, tile.item.budget.percent)}%` }" /></span>
      </RouterLink>
    </div>
  </div>
</template>

<style scoped>
.tiles {
  position: relative;
  height: 288px;
}
.tile {
  position: absolute;
  container-type: size;
}
a {
  position: relative;
  isolation: isolate;
  display: flex;
  flex-direction: column;
  height: 100%;
  padding: 11px 14px 14px;
  overflow: hidden;
  border-radius: 14px;
  background: linear-gradient(135deg, color-mix(in srgb, var(--c), white 6%), color-mix(in srgb, var(--c), black 12%));
  text-decoration: none;
  white-space: nowrap;
  color: #fff;
  transition: filter 150ms;
}
a:hover {
  filter: brightness(1.1);
}
a > svg {
  position: absolute;
  right: -90px;
  bottom: -90px;
  z-index: -1;
  width: 240px;
  height: 240px;
  fill: none;
  stroke: rgb(255 255 255 / 15%);
}
.name {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 0.8125rem;
}
.name svg {
  flex: none;
}
.name span,
strong {
  overflow: hidden;
  text-overflow: ellipsis;
}
.short {
  display: none;
}
strong {
  font-size: 0.9375rem;
  line-height: 1.5;
}
.more {
  margin-top: auto;
  font-size: 0.75rem;
}
.bar {
  flex: none;
  height: 5px;
  margin-top: 7px;
  border-radius: 3px;
  background: rgb(255 255 255 / 25%);
}
.bar i {
  display: block;
  height: 100%;
  border-radius: 3px;
  background: #fff;
}
/* Large tiles get larger text, small ones leave something out. */
@container (width > 220px) and (height > 125px) {
  a {
    padding: 16px;
  }
  .name {
    font-size: 0.9375rem;
  }
  strong {
    font-size: 1.5rem;
    line-height: 1.4;
  }
}
@container (height < 92px) {
  .more {
    display: none;
  }
  .bar {
    margin-top: auto;
  }
}
@container (height < 78px) {
  .bar {
    display: none;
  }
}
@container (width < 170px) {
  .long {
    display: none;
  }
  .short {
    display: inline;
  }
}
@container (width < 130px) {
  a {
    padding-inline: 10px;
  }
  .name svg {
    display: none;
  }
  strong {
    font-size: 0.8125rem;
  }
}
@media (width < 640px) {
  .tiles {
    height: 420px;
  }
}
</style>
