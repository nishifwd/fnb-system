import { useEffect, useState, type FormEvent } from 'react'
import { createPortal } from 'react-dom'
import { Button } from '@heroui/react'
import { ApiError, api, preparationLabel, type PaymentMethod, type ServiceTable, type TableBill } from '../api'

type CheckoutMethod = Exclude<PaymentMethod, 'e_wallet'>

function TableReceipt({ bill }: { bill: TableBill }) {
  return <article className="receipt-sheet">
    <header><h1>{bill.orders[0]?.bill.business.name ?? 'F&B System'}</h1><h2>Table receipt {bill.number}</h2><p>Table {bill.table_label} · {bill.orders.length} orders</p><p>{bill.paid_at ? new Date(bill.paid_at).toLocaleString() : 'Payment pending'}</p></header>
    <div className="receipt-lines">{bill.orders.map(({ order }) => <div key={order.id}><strong>Order #{order.id}</strong>{order.items.map((item) => <div key={item.id}><div className="receipt-row"><span>{item.quantity} × {item.name}</span><strong>{bill.currency} {item.line_total}</strong></div>{item.preparation && <small>{preparationLabel(item.preparation)}</small>}{item.remark && <small>Remark: {item.remark}</small>}</div>)}</div>)}</div>
    <div className="receipt-totals"><div className="receipt-row"><span>Subtotal</span><span>{bill.currency} {bill.subtotal}</span></div>{Number(bill.discount_amount) > 0 && <div className="receipt-row"><span>Discount</span><span>− {bill.currency} {bill.discount_amount}</span></div>}{Number(bill.service_charge_amount) > 0 && <div className="receipt-row"><span>Service charge</span><span>{bill.currency} {bill.service_charge_amount}</span></div>}{Number(bill.tax_amount) > 0 && <div className="receipt-row"><span>Tax</span><span>{bill.currency} {bill.tax_amount}</span></div>}<div className="receipt-row receipt-grand"><strong>Total</strong><strong>{bill.currency} {bill.grand_total}</strong></div></div>
    <footer>{bill.paid_at ? `Paid by ${bill.payment_method}${bill.payment_reference ? ` · Ref: ${bill.payment_reference}` : ''} · Thank you` : 'Payment pending'}</footer>
  </article>
}

export function TableCheckout({ onPaid, onSelect, selectedOrderId }: { onPaid: () => Promise<void>, onSelect: () => void, selectedOrderId: number | null }) {
  const [tables, setTables] = useState<ServiceTable[]>([])
  const [bill, setBill] = useState<TableBill | null>(null)
  const [discount, setDiscount] = useState('0')
  const [method, setMethod] = useState<CheckoutMethod>('cash')
  const [reference, setReference] = useState('')
  const [confirmed, setConfirmed] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')

  useEffect(() => { void api.serviceCatalog().then((catalog) => setTables(catalog.tables)).catch((caught) => setError(caught instanceof Error ? caught.message : 'Could not load tables.')) }, [])

  async function openBill(visitId: number) {
    onSelect()
    setBill(null)
    setBusy(true); setError(''); setMessage('')
    try { setBill(await api.tableVisitBill(visitId)); setDiscount('0'); setConfirmed(false) }
    catch (caught) { setBill(null); setError(caught instanceof Error ? caught.message : 'Could not open table bill.') }
    finally { setBusy(false) }
  }

  async function preview() {
    if (!bill) return
    setBusy(true); setError('')
    try { setBill(await api.tableVisitBill(bill.visit_id, discount)) }
    catch (caught) { setError(caught instanceof Error ? caught.message : 'Could not preview table bill.') }
    finally { setBusy(false) }
  }

  async function pay(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!bill || Number(discount) !== Number(bill.discount_amount) || (method !== 'cash' && !confirmed)) return
    if (!window.confirm(`Record ${bill.currency} ${bill.grand_total} for table ${bill.table_label}?`)) return
    setBusy(true); setError('')
    try {
      const paid = await api.payTableVisit(bill.visit_id, method, discount, bill.grand_total, reference.trim() || null)
      setBill(paid)
      setMessage(`Table payment recorded. Receipt ${paid.number} is ready to print.`)
      void onPaid().catch(() => {})
      void api.serviceCatalog().then((catalog) => setTables(catalog.tables)).catch(() => {})
    } catch (caught) {
      if (caught instanceof ApiError && caught.status === 409) {
        try { setBill(await api.tableVisitBill(bill.visit_id, discount)); setConfirmed(false) } catch { setBill(null) }
      }
      setError(caught instanceof Error ? caught.message : 'Could not record table payment.')
    } finally { setBusy(false) }
  }

  const visibleBill = selectedOrderId === null ? bill : null
  return <section className="panel table-checkout"><div className="panel-heading"><h2>Pay together at a table</h2><Button variant="secondary" isDisabled={busy} onPress={() => void api.serviceCatalog().then((catalog) => setTables(catalog.tables)).catch((caught) => setError(caught instanceof Error ? caught.message : 'Could not refresh tables.'))}>Refresh tables</Button></div>
    <p>Guests may pay each order separately below, or pay all unpaid orders from this visit together here.</p>
    {error && <div className="error-message" role="alert">{error}</div>}{message && <div className="success-message" role="status">{message}</div>}
    <div className="table-checkout-list">{tables.map((table) => {
      const visitId = table.visit?.id
      return visitId ? <Button key={table.id} variant="secondary" isDisabled={busy} onPress={() => void openBill(visitId)}>Table {table.label}</Button> : null
    })}</div>
    {tables.every((table) => !table.visit) && <p>No occupied tables.</p>}
    {visibleBill && <><TableReceipt bill={visibleBill} />{visibleBill.paid_at ? <Button onPress={() => window.print()}>Print table receipt</Button> : <form className="billing-checkout" onSubmit={(event) => void pay(event)}>
      <label className="field">Discount ({visibleBill.currency})<input type="number" min="0" max={visibleBill.subtotal} step="0.01" value={discount} onChange={(event) => setDiscount(event.target.value)} required /></label>
      <label className="field">Payment method<select value={method} onChange={(event) => { setMethod(event.target.value as CheckoutMethod); setConfirmed(false) }}><option value="cash">Cash</option><option value="card">Card terminal</option><option value="qr">QR payment</option></select></label>
      {method === 'qr' && <div className="payment-instructions">{visibleBill.payment_qr_available ? <img src="/api/v1/business/payment-qr" alt="Business payment QR" /> : <p>Use the business's bank-issued QR standee.</p>}<p>Ask the customer to pay {visibleBill.currency} {visibleBill.grand_total}. Verify payment in the provider app.</p></div>}
      {method === 'card' && <p className="payment-instructions">Charge {visibleBill.currency} {visibleBill.grand_total} on the terminal and verify approval.</p>}
      {method !== 'cash' && <><label className="field">Transaction reference (optional)<input value={reference} onChange={(event) => setReference(event.target.value)} maxLength={100} /></label><label className="billing-confirm"><input type="checkbox" checked={confirmed} onChange={(event) => setConfirmed(event.target.checked)} required /> I verified payment in the terminal or provider app.</label></>}
      <div className="billing-actions"><Button type="button" variant="secondary" isDisabled={busy} onPress={() => void preview()}>Preview total</Button><Button type="submit" isDisabled={busy || Number(discount) !== Number(visibleBill.discount_amount) || (method !== 'cash' && !confirmed)}>Record table payment</Button></div>
    </form>}</>}
    {visibleBill?.paid_at && createPortal(<div className="receipt-print"><TableReceipt bill={visibleBill} /></div>, document.body)}
  </section>
}
