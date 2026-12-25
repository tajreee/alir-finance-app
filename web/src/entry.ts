import { shallowRef } from 'vue'

import type { Transaction } from '@/api/ledger'

/**
 * Which transaction is open in the dialog: an existing one, a new one, or none. The dialog is in
 * AppLayout, so every page can open it.
 */
export const entry = shallowRef<Transaction | 'new'>()
