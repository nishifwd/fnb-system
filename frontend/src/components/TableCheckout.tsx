import { useEffect, useRef, useState } from 'react'
import { ApiError, api, type ServiceTable, type TableBill, tableName } from '../api'
import { receiptOfTable } from '../receiptData'
import { CheckoutSheet } from './CheckoutSheet'
import type { PaymentChoice } from './PaymentForm'
import { AlertBanner } from './uistacks/alert-banner'
import { Badge } from './uistacks/badge'
import { sortTables } from '../tables'

type Props = {
  /** Called after a table is paid, so the order list can refresh. */
  onPaid: () => Promise<void>
  /** Changes when something outside paid an order, so the tables reload. */
  version: number
}

/** Tables with guests still at them: one tap opens everything they owe, to pay in one go. */
export function TableCheckout({ onPaid, version }: Props) {
  const [tables, setTables] = useState<ServiceTable[] | null>(null)
  const [bill, setBill] = useState<TableBill | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [checkoutError, setCheckoutError] = useState('')
  const [message, setMessage] = useState('')
  const previewSeq = useRef(0)

  async function loadTables() {
    const catalog = await api.serviceCatalog()
    setTables(catalog.tables)
  }

  useEffect(() => {
    let active = true
    void api.serviceCatalog().then((catalog) => { if (active) { setTables(catalog.tables); setError('') } })
      .catch((caught) => { if (active) setError(caught instanceof Error ? caught.message : 'Could not load tables.') })
    return () => { active = false }
  }, [version])

  async function openBill(visitId: number) {
    setBusy(true); setError(''); setCheckoutError(''); setMessage('')
    try { setBill(await api.tableVisitBill(visitId)) }
    catch (caught) { setError(caught instanceof Error ? caught.message : 'Could not open the table bill.') }
    finally { setBusy(false) }
  }

  async function preview(discount: string) {
    if (!bill) return
    const visitId = bill.visit_id
    const mine = ++previewSeq.current
    setCheckoutError('')
    try {
      const next = await api.tableVisitBill(visitId, discount)
      if (mine === previewSeq.current) setBill((current) => current?.visit_id === visitId ? next : current)
    } catch (caught) {
      if (mine === previewSeq.current) setCheckoutError(caught instanceof Error ? caught.message : 'Could not update the total.')
      throw caught
    }
  }

  async function pay({ method, discount, reference }: PaymentChoice) {
    if (!bill) return
    previewSeq.current++
    setBusy(true); setCheckoutError('')
    try {
      const paid = await api.payTableVisit(bill.visit_id, method, discount, bill.grand_total, reference)
      setBill(paid)
      setMessage(`Receipt ${paid.number} is ready to save or share.`)
      void onPaid().catch(() => {})
      void loadTables().catch(() => {})
    } catch (caught) {
      if (caught instanceof ApiError && caught.status === 409) {
        try { setBill(await api.tableVisitBill(bill.visit_id, discount)) } catch { /* keep the payment error visible */ }
      }
      setCheckoutError(caught instanceof Error ? caught.message : 'Could not record the payment.')
    } finally { setBusy(false) }
  }

  // Takeaway-only businesses have no tables, so there is nothing to show.
  if (tables && tables.length === 0 && !error) return null
  const occupied = sortTables(tables ?? []).filter((table) => table.visit)

  return <section className="grid gap-3" aria-labelledby="table-pay-title">
    <div>
      <h2 id="table-pay-title" className="text-base font-semibold leading-6">Tables with guests</h2>
      <p className="text-[13px] leading-5 text-fg-muted">Tap a table to see its bill or pay everything it ordered in one go. Paid tables stay here until every order is served.</p>
    </div>
    {error && <AlertBanner variant="danger" title="Could not load tables">{error}</AlertBanner>}
    {tables && occupied.length === 0 && !error && <p className="rounded-2xl bg-subtle px-4 py-3 text-sm text-fg-muted">No guests are at a table right now.</p>}
    {occupied.length > 0 && <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-6">
      {occupied.map((table) => <button
        key={table.id}
        type="button"
        disabled={busy}
        aria-label={`Open the bill for ${tableName(table.label)}`}
        onClick={() => void openBill(table.visit!.id)}
        className="flex min-h-[88px] flex-col justify-between rounded-[16px] bg-surface p-3 text-left shadow-[var(--shadow-control)] outline-none transition-shadow hover:shadow-[var(--shadow-card)] focus-visible:ring-2 focus-visible:ring-[var(--select)] focus-visible:ring-offset-2 disabled:opacity-60"
      >
        <span className="text-lg font-semibold leading-6 tracking-[-0.01em] text-fg">{table.label}</span>
        <span className="flex w-full items-center justify-between gap-2 text-xs text-fg-muted">
          <Badge size="sm" tone={table.visit?.paid ? 'success' : 'warning'} dot>{table.visit?.paid ? 'Paid' : 'Unpaid'}</Badge>
          <span>{table.capacity} seats</span>
        </span>
      </button>)}
    </div>}
    {bill && <CheckoutSheet
      title={tableName(bill.table_label)}
      description="Everything this table has ordered"
      onClose={() => { previewSeq.current++; setBill(null) }}
      receipt={receiptOfTable(bill)}
      bill={bill}
      formKey={bill.visit_id}
      subject={tableName(bill.table_label)}
      busy={busy}
      error={checkoutError}
      success={message}
      onPreview={preview}
      onRecord={pay}
    />}
  </section>
}
