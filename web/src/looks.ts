import { ArrowLeftRight, Banknote, Briefcase, Clapperboard, Coins, CreditCard, Gift, HandCoins, HeartPulse, House, Landmark, ReceiptText, ShoppingBag, Smartphone, Tag, TrainFront, Utensils } from '@lucide/vue'
import { type Component, ref } from 'vue'

import type { Account, AccountType, Category } from '@/api/ledger'
import { read, write } from '@/storage'
import { isDebt } from '@/stores/ledger'

/** Colours and icons, see design/README.md. The colours follow rupiah notes. */
export interface Look {
  color: string
  icon: Component
}

const GREY = '#51625e'
const CATEGORIES: Record<string, Look> = {
  Housing: { color: '#1f4e9e', icon: House },
  Food: { color: '#14714a', icon: Utensils },
  Bills: { color: '#6a3fa0', icon: ReceiptText },
  Shopping: { color: '#a8560f', icon: ShoppingBag },
  Entertainment: { color: '#a63a74', icon: Clapperboard },
  Transport: { color: '#6f6d0c', icon: TrainFront },
  Health: { color: GREY, icon: HeartPulse },
  'Other expenses': { color: GREY, icon: Gift },
  Salary: { color: '#10503f', icon: Briefcase },
  'Other income': { color: '#10503f', icon: Coins },
}
const NOTES = ['#1f4e9e', '#a8560f', '#6a3fa0', '#14714a', '#a63a74', '#6f6d0c']

export const TRANSFER: Look = { color: GREY, icon: ArrowLeftRight }
export const NO_CATEGORY: Look = { color: GREY, icon: Tag }

const RENAMED = 'alir.looks'
/** The first names of renamed categories, as "id:name", because the look depends on that name. */
const firstNames = ref(new Map((read(RENAMED) ?? '').split(',').filter(Boolean).map((pair) => pair.split(':') as [string, string])))

/** Call this before a category gets a new name, so that Food stays green when it is called Makan. */
export function keepLook(category: Category) {
  if (!(category.name in CATEGORIES) || firstNames.value.has(category.id)) return
  firstNames.value = new Map(firstNames.value).set(category.id, category.name)
  write(RENAMED, [...firstNames.value].map((pair) => pair.join(':')).join(','))
}

/** The ledger does not store looks. A category that we do not know gets a colour that depends on its id, so it never changes. */
export function categoryLook(category: Category | undefined): Look {
  if (!category) return NO_CATEGORY
  const number = [...category.id].reduce((total, letter) => (total * 31 + letter.charCodeAt(0)) >>> 0, 0)
  return CATEGORIES[firstNames.value.get(category.id) ?? category.name] ?? { color: NOTES[number % NOTES.length]!, icon: Tag }
}

/** Each account gets the next note. Money that is owed is always dark. */
export function accountColor(account: Account, all: Account[]): string {
  if (isDebt(account.type)) return 'light-dark(#26332f, #3b4b46)'
  return NOTES[Math.max(0, all.filter((other) => !isDebt(other.type)).findIndex((other) => other.id === account.id)) % NOTES.length]!
}

export const ACCOUNT_TYPES: Record<AccountType, { label: string; icon: Component }> = {
  BANK: { label: 'Bank account', icon: Landmark },
  E_WALLET: { label: 'E-wallet', icon: Smartphone },
  CASH: { label: 'Cash', icon: Banknote },
  CREDIT_CARD: { label: 'Credit card', icon: CreditCard },
  LOAN: { label: 'Loan', icon: HandCoins },
}
