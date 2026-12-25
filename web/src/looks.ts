import { ArrowLeftRight, Baby, Banknote, Briefcase, Car, ChartLine, Clapperboard, Coffee, Coins, CreditCard, Dumbbell, Gamepad2, Gift, GraduationCap, HandCoins, HandHeart, HeartPulse, House, Landmark, Laptop, PawPrint, Plane, ReceiptText, Shirt, ShoppingBag, ShoppingCart, Smartphone, Tag, TrainFront, Users, Utensils, Wrench } from '@lucide/vue'
import type { Component } from 'vue'

import type { Account, AccountType, Category, CategoryIcon } from '@/api/ledger'
import { isDebt } from '@/stores/ledger'

/** Colours and icons, see design/README.md. The colours follow rupiah notes. */
export interface Look {
  color: string
  icon: Component
}

const GREY = '#51625e'
const NOTES = ['#1f4e9e', '#a8560f', '#6a3fa0', '#14714a', '#a63a74', '#6f6d0c']
const [BLUE, ORANGE, PURPLE, GREEN, PINK, OLIVE] = NOTES as [string, string, string, string, string, string]
const DARK_GREEN = '#10503f'

/** The ledger only knows what a category is about. How that looks is decided here. In the order of the dialog. */
export const CATEGORY_ICONS: Record<CategoryIcon, Look & { label: string }> = {
  LABEL: { label: 'Label', color: GREY, icon: Tag },
  FOOD: { label: 'Food', color: GREEN, icon: Utensils },
  GROCERIES: { label: 'Groceries', color: GREEN, icon: ShoppingCart },
  COFFEE: { label: 'Coffee', color: ORANGE, icon: Coffee },
  HOME: { label: 'Home', color: BLUE, icon: House },
  BILLS: { label: 'Bills', color: PURPLE, icon: ReceiptText },
  PHONE: { label: 'Phone', color: PURPLE, icon: Smartphone },
  REPAIRS: { label: 'Repairs', color: BLUE, icon: Wrench },
  TRANSPORT: { label: 'Transport', color: OLIVE, icon: TrainFront },
  CAR: { label: 'Car', color: OLIVE, icon: Car },
  TRAVEL: { label: 'Travel', color: BLUE, icon: Plane },
  SHOPPING: { label: 'Shopping', color: ORANGE, icon: ShoppingBag },
  CLOTHES: { label: 'Clothes', color: PINK, icon: Shirt },
  ENTERTAINMENT: { label: 'Entertainment', color: PINK, icon: Clapperboard },
  GAMES: { label: 'Games', color: PURPLE, icon: Gamepad2 },
  SPORT: { label: 'Sport', color: ORANGE, icon: Dumbbell },
  HEALTH: { label: 'Health', color: GREY, icon: HeartPulse },
  FAMILY: { label: 'Family', color: PINK, icon: Users },
  BABY: { label: 'Baby', color: PINK, icon: Baby },
  PETS: { label: 'Pets', color: ORANGE, icon: PawPrint },
  EDUCATION: { label: 'Education', color: BLUE, icon: GraduationCap },
  GIFT: { label: 'Gift', color: GREY, icon: Gift },
  DONATION: { label: 'Donation', color: GREEN, icon: HandHeart },
  WORK: { label: 'Work', color: DARK_GREEN, icon: Briefcase },
  FREELANCE: { label: 'Freelance', color: DARK_GREEN, icon: Laptop },
  INVESTMENT: { label: 'Investment', color: DARK_GREEN, icon: ChartLine },
  MONEY: { label: 'Money', color: DARK_GREEN, icon: Coins },
}

export const TRANSFER: Look = { color: GREY, icon: ArrowLeftRight }
export const NO_CATEGORY: Look = { color: GREY, icon: Tag }

/** The general icon has a colour that depends on the category's id, so it is different for each but never changes. */
export function categoryLook(category: Pick<Category, 'id' | 'icon'> | undefined): Look {
  if (!category) return NO_CATEGORY
  if (category.icon !== 'LABEL') return CATEGORY_ICONS[category.icon] ?? NO_CATEGORY // a newer ledger may know more icons
  const number = [...category.id].reduce((total, letter) => (total * 31 + letter.charCodeAt(0)) >>> 0, 0)
  return { color: NOTES[number % NOTES.length]!, icon: Tag }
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
