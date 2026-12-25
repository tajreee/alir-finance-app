import type { Transaction } from '@/api/ledger'
import { categoryLook, TRANSFER } from '@/looks'
import { change, rupiah } from '@/money'
import { useLedger } from '@/stores/ledger'

type Described = Pick<Transaction, 'type' | 'categoryId' | 'accountId' | 'amount' | 'description'> & { toAccountId?: string | null }

/** How a transaction is shown in lists. */
export function useDescribe() {
  const ledger = useLedger()
  const kind = (t: Described) => (t.type === 'TRANSFER' ? 'Transfer' : (ledger.category(t.categoryId)?.name ?? ''))
  return {
    kind,
    look: (t: Described) => (t.type === 'TRANSFER' ? TRANSFER : categoryLook(ledger.category(t.categoryId))),
    title: (t: Described) => t.description || kind(t),
    accounts: (t: Described) => [t.accountId, t.toAccountId].filter(Boolean).map((id) => ledger.account(id)?.name).join(' to '),
    amount: (t: Described) => (t.type === 'TRANSFER' ? rupiah(t.amount) : change(t.type === 'INCOME' ? t.amount : -t.amount)),
  }
}
