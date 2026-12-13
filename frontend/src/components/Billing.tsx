import { useEffect, useRef, useState } from 'react'
import { ChevronLeft, ChevronRight, RefreshCw, ShoppingBag, UtensilsCrossed } from 'lucide-react'
import { ApiError, api, orderDestination, type BillingDetail, type BillingHistory, type OrderStatus, type ServiceOrder } from '../api'
import { receiptOfOrder } from '../receiptData'
import { CheckoutSheet } from './CheckoutSheet'
import type { PaymentChoice } from './PaymentForm'
import { TableCheckout } from './TableCheckout'
import { AlertBanner } from './uistacks/alert-banner'
import { Badge } from './uistacks/badge'
import { Button } from './uistacks/button'
import { EmptyState } from './uistacks/empty-state'
import { SkeletonLayout } from './uistacks/skeleton'
import { Tabs } from './uistacks/tabs'
import { pageLead, pageTitle } from './ui'

type Filter = 'all' | 'unpaid' | 'paid'

const filterTabs = [
  { value: 'all', label: 'All orders' },
  { value: 'unpaid', label: 'Unpaid' },
  { value: 'paid', label: 'Paid' },
] as const satisfies readonly { value: Filter, label: string }[]

const emptyCopy: Record<Filter, { title: string, description: string }> = {
  all: { title: 'No orders yet', description: 'Orders appear here as soon as they are placed.' },
  unpaid: { title: 'Nothing is waiting for payment', description: 'Every order so far has been paid. Nice and tidy.' },
  paid: { title: 'No paid orders yet', description: 'Paid orders and their receipts will show up here.' },
}

const statusNames: Record<OrderStatus, string> = { placed: 'Order placed', preparing: 'Preparing', ready: 'Ready', served: 'Served' }

function orderTime(order: ServiceOrder): string {
  return new Date(order.created_at).toLocaleString([], { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })
}

export function Billing() {
  const [filter, setFilter] = useState<Filter>('all')
  const [page, setPage] = useState(1)
  const [history, setHistory] = useState<BillingHistory | null>(null)
  const [selected, setSelected] = useState<BillingDetail | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [checkoutError, setCheckoutError] = useState('')
  const [message, setMessage] = useState('')
  /** Bumped when an order is paid so the tables section reloads too. */
  const [version, setVersion] = useState(0)
  const previewSeq = useRef(0)

  useEffect(() => {
    let active = true
    void api.billingOrders(filter, page).then((result) => {
      if (active) { setHistory(result); setError('') }
    }).catch((caught) => {
      if (active) setError(caught instanceof Error ? caught.message : 'Could not load orders.')
    })
    return () => { active = false }
  }, [filter, page])

  async function refreshHistory() {
    setHistory(await api.billingOrders(filter, page))
  }

  async function refreshAll() {
    setError('')
    setVersion((value) => value + 1)
    try { await refreshHistory() } catch (caught) { setError(caught instanceof Error ? caught.message : 'Could not refresh orders.') }
  }

  async function openOrder(id: number) {
    setBusy(true)
    setError('')
    setCheckoutError('')
    setMessage('')
    try { setSelected(await api.billingOrder(id)) }
    catch (caught) { setError(caught instanceof Error ? caught.message : 'Could not open the bill.') }
    finally { setBusy(false) }
  }

  async function preview(discount: string) {
    if (!selected) return
    const id = selected.order.id
    const mine = ++previewSeq.current
    setCheckoutError('')
    try {
      const detail = await api.billingOrder(id, discount)
      if (mine === previewSeq.current) setSelected((current) => current?.order.id === id ? detail : current)
    } catch (caught) {
      if (mine === previewSeq.current) setCheckoutError(caught instanceof Error ? caught.message : 'Could not update the total.')
      throw caught
    }
  }

  async function pay({ method, discount, reference }: PaymentChoice) {
    if (!selected) return
    const current = selected
    previewSeq.current++
    setBusy(true)
    setCheckoutError('')
    try {
      const detail = await api.payOrder(current.order.id, method, discount, current.bill.grand_total, reference)
      setSelected(detail)
      setMessage(`Receipt ${detail.bill.number} is ready to save or share.`)
      setVersion((value) => value + 1)
      void refreshHistory().catch(() => {})
    } catch (caught) {
      if (caught instanceof ApiError && caught.status === 409) {
        try { setSelected(await api.billingOrder(current.order.id, discount)) } catch { /* keep the payment error visible */ }
      }
      setCheckoutError(caught instanceof Error ? caught.message : 'Could not record the payment.')
    } finally { setBusy(false) }
  }

  function changeFilter(next: Filter) {
    if (next === filter && page === 1) return
    setFilter(next)
    setPage(1)
    setHistory(null)
    setError('')
  }

  function changePage(next: number) {
    setPage(next)
    setHistory(null)
  }

  return <div className="grid grid-cols-[minmax(0,1fr)] gap-8">
    <header className="flex flex-wrap items-start justify-between gap-3">
      <div>
        <p className="text-[13px] text-fg-muted">Checkout</p>
        <h1 className={pageTitle}>Billing</h1>
        <p className={pageLead}>Take payment, look back at past orders, and share receipts.</p>
      </div>
      <Button variant="secondary" leadingIcon={<RefreshCw />} onClick={() => void refreshAll()}>Refresh</Button>
    </header>

    {error && <AlertBanner variant="danger" title="Something went wrong" dismissible onOpenChange={(open) => { if (!open) setError('') }}>{error}</AlertBanner>}

    <TableCheckout onPaid={refreshHistory} version={version} />

    <section className="grid gap-4" aria-labelledby="orders-title">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 id="orders-title" className="text-base font-semibold leading-6">Orders</h2>
          <p className="text-[13px] leading-5 text-fg-muted">Tap an order to see its bill, take payment, or get the receipt.</p>
        </div>
        <Tabs label="Show orders" variant="pill" items={filterTabs.map(({ value, label }) => ({ value, label }))} value={filter} onValueChange={(value) => changeFilter(value as Filter)} />
      </div>

      {!history && !error && <SkeletonLayout layout="list" rows={4} label="Loading orders" />}
      {history?.orders.length === 0 && <EmptyState variant="first-use" title={emptyCopy[filter].title} description={emptyCopy[filter].description} />}
      {history && history.orders.length > 0 && <>
        <p className="text-[13px] text-fg-muted" aria-live="polite">{history.total} {history.total === 1 ? 'order' : 'orders'}</p>
        <ul className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
          {history.orders.map((order) => {
            const paid = order.paid_at !== null
            return <li key={order.id}>
              <button
                type="button"
                disabled={busy}
                onClick={() => void openOrder(order.id)}
                aria-label={`Open the bill for order ${order.id}, ${orderDestination(order)}, ${paid ? 'paid' : 'waiting for payment'}`}
                className="flex w-full items-center gap-3 rounded-[16px] bg-surface p-4 text-left shadow-[var(--shadow-control)] outline-none transition-shadow hover:shadow-[var(--shadow-card)] focus-visible:ring-2 focus-visible:ring-[var(--select)] focus-visible:ring-offset-2 disabled:opacity-60"
              >
                <span className="hidden size-10 flex-none place-items-center rounded-full bg-subtle text-fg-muted min-[360px]:grid" aria-hidden="true">
                  {order.order_type === 'takeaway' ? <ShoppingBag size={18} /> : <UtensilsCrossed size={18} />}
                </span>
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-[15px] font-semibold leading-5">{orderDestination(order)}</span>
                  <span className="mt-0.5 block truncate text-xs leading-4 text-fg-muted">#{order.id} · {orderTime(order)}</span>
                  <span className="mt-0.5 block truncate text-xs leading-4 text-fg-muted">{statusNames[order.status]}</span>
                </span>
                <span className="flex flex-none flex-col items-end gap-1.5">
                  <span className="text-[15px] font-semibold tabular-nums">{order.currency} {order.grand_total ?? order.total}</span>
                  <Badge tone={paid ? 'success' : 'warning'} dot>{paid ? 'Paid' : 'Unpaid'}</Badge>
                </span>
              </button>
            </li>
          })}
        </ul>
      </>}
      {history && history.pages > 1 && <nav className="flex items-center justify-between gap-3" aria-label="Pages of orders">
        <Button variant="secondary" size="sm" leadingIcon={<ChevronLeft />} disabled={page <= 1} onClick={() => changePage(page - 1)}>Previous</Button>
        <span className="text-[13px] text-fg-muted">Page {page} of {history.pages}</span>
        <Button variant="secondary" size="sm" trailingIcon={<ChevronRight />} disabled={page >= history.pages} onClick={() => changePage(page + 1)}>Next</Button>
      </nav>}
    </section>

    {selected && <CheckoutSheet
      title={orderDestination(selected.order)}
      description={`Order #${selected.order.id} · ${orderTime(selected.order)}`}
      onClose={() => { previewSeq.current++; setSelected(null); setMessage(''); setCheckoutError('') }}
      receipt={receiptOfOrder({ items: selected.order.items, bill: selected.bill })}
      bill={selected.bill}
      formKey={selected.order.id}
      subject={`order #${selected.order.id}`}
      busy={busy}
      error={checkoutError}
      success={message}
      warning={selected.online_issue}
      onPreview={preview}
      onRecord={pay}
    />}
  </div>
}
