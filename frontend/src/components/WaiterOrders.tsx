import { useEffect, useRef, useState } from 'react'
import { Check, Pencil, Plus, RefreshCw, ShoppingBag, Trash2, Utensils } from 'lucide-react'
import { api, orderDestination, type OrderLine, preparationLabel, type OrderItemInput, type OrderStatus, type ServiceCatalog, type ServiceMenuItem, type ServiceOrder, tableName } from '../api'
import { OrderItemCustomizer, type CartLine } from './OrderItemCustomizer'
import { ServeChecklist } from './ServeChecklist'
import { TablePicker } from './TablePicker'
import { AlertBanner } from './uistacks/alert-banner'
import { Badge } from './uistacks/badge'
import { Button } from './uistacks/button'
import { EmptyState } from './uistacks/empty-state'
import { FilterChips } from './uistacks/filter-chips'
import { Input } from './uistacks/input'
import { Skeleton, SkeletonGroup } from './uistacks/skeleton'
import { Tabs } from './uistacks/tabs'
import { Textarea } from './uistacks/textarea'
import { card, pageLead, pageTitle } from './ui'

const statusTone = { placed: 'neutral', preparing: 'warning', ready: 'success', served: 'neutral' } as const satisfies Record<OrderStatus, 'neutral' | 'warning' | 'success'>
const statusLabel = { placed: 'Waiting', preparing: 'Preparing', ready: 'Ready', served: 'Served' } as const satisfies Record<OrderStatus, string>

export function WaiterOrders() {
  const [catalog, setCatalog] = useState<ServiceCatalog | null>(null)
  const [orders, setOrders] = useState<ServiceOrder[]>([])
  const [tableId, setTableId] = useState<number | null>(null)
  const [orderType, setOrderType] = useState<'dine_in' | 'takeaway'>('dine_in')
  const [pickupName, setPickupName] = useState('')
  const [cart, setCart] = useState<CartLine[]>([])
  const nextCartKey = useRef(0)
  const [editing, setEditing] = useState<{ item: ServiceMenuItem, line?: CartLine } | null>(null)
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const [category, setCategory] = useState<string[]>([])
  const composerRef = useRef<HTMLElement>(null)
  const [composerVisible, setComposerVisible] = useState(false)
  const [busyItemId, setBusyItemId] = useState<number | null>(null)

  async function refreshOrders() { setOrders(await api.orders()) }
  async function refreshCatalog() { setCatalog(await api.serviceCatalog()) }

  async function changeVisit(action: 'open' | 'close') {
    if (!selectedTable) return
    setBusy(true)
    setError('')
    try {
      if (action === 'open') await api.openTableVisit(selectedTable.id)
      else await api.closeTableVisit(selectedTable.id)
      await refreshCatalog()
      setMessage(action === 'open' ? `${tableName(selectedTable.label)} is seated. Guests can scan its QR and order.` : `${tableName(selectedTable.label)} is free for the next guests.`)
    } catch (caught) { setError(caught instanceof Error ? caught.message : 'Could not update table.') }
    finally { setBusy(false) }
  }

  useEffect(() => {
    let active = true
    void Promise.all([api.serviceCatalog(), api.orders()]).then(([nextCatalog, nextOrders]) => {
      if (active) {
        setCatalog(nextCatalog)
        setOrders(nextOrders)
        setOrderType(nextCatalog.service_mode === 'takeaway' ? 'takeaway' : 'dine_in')
      }
    }).catch((caught) => { if (active) setError(caught instanceof Error ? caught.message : 'Could not load service.') })
    const timer = window.setInterval(() => { void api.orders().then((next) => { if (active) setOrders(next) }).catch(() => {}) }, 10000)
    return () => { active = false; window.clearInterval(timer) }
  }, [])

  async function placeOrder() {
    if (orderType === 'dine_in' && tableId === null) return
    const items: OrderItemInput[] = cart.map(({ menu_item_id, quantity, preparation, remark }) => {
      const base = { menu_item_id, quantity, remark }
      if (!preparation) return base
      return {
        ...base,
        size: preparation.size,
        ...(preparation.temperature && { temperature: preparation.temperature }),
        ...(preparation.sugar && { sugar: preparation.sugar }),
        ...(preparation.ice && { ice: preparation.ice }),
      }
    })
    if (items.length === 0) { setError('Choose at least one menu item.'); return }
    setBusy(true)
    setError('')
    setMessage('')
    try {
      const order = await api.placeOrder({
        order_type: orderType,
        ...(orderType === 'dine_in' ? { dining_table_id: tableId ?? undefined } : { pickup_name: pickupName.trim() || null }),
        note: note.trim() || null,
        items,
      })
      setCart([])
      setNote('')
      setPickupName('')
      setOrders((current) => [order, ...current])
      if (orderType === 'dine_in') void refreshCatalog().catch(() => {})
      setMessage(`Order #${order.id} sent to the kitchen.`)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not place order.')
    } finally { setBusy(false) }
  }

  async function markServed(order: ServiceOrder) {
    setBusy(true)
    setError('')
    try {
      await api.updateOrderStatus(order.id, 'served')
      setOrders((current) => current.filter((entry) => entry.id !== order.id))
      if (order.order_type === 'dine_in') void refreshCatalog().catch(() => {})
      setMessage(`Order #${order.id} marked ${order.order_type === 'takeaway' ? 'collected' : 'served'}.`)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not update order.')
    } finally { setBusy(false) }
  }

  async function serveItem(order: ServiceOrder, item: OrderLine, served: boolean) {
    setBusyItemId(item.id)
    setError('')
    try {
      const updated = await api.updateItemStatus(order.id, item.id, served ? 'served' : 'ready')
      if (updated.status === 'served') {
        setOrders((current) => current.filter((entry) => entry.id !== updated.id))
        if (order.order_type === 'dine_in') void refreshCatalog().catch(() => {})
        setMessage(`Order #${order.id} is complete.`)
      } else {
        setOrders((current) => current.map((entry) => entry.id === updated.id ? updated : entry))
      }
    } catch (caught) {
      await refreshOrders().catch(() => {})
      setError(caught instanceof Error ? caught.message : 'Could not update this item.')
    } finally { setBusyItemId(null) }
  }

  const selectedTable = catalog?.tables.find((table) => table.id === tableId)
  const tableOrders = selectedTable ? orders.filter((order) => order.dining_table_id === selectedTable.id) : []
  const canOrder = orderType === 'takeaway' || selectedTable !== undefined
  const total = cart.reduce((sum, line) => sum + line.price * line.quantity, 0)
  const itemCount = cart.reduce((sum, line) => sum + line.quantity, 0)
  const menuGroups = new Map<string, ServiceMenuItem[]>()
  for (const item of catalog?.menu ?? []) {
    const group = menuGroups.get(item.category) ?? []
    group.push(item)
    menuGroups.set(item.category, group)
  }
  const activeCategory = category[0] !== undefined && menuGroups.has(category[0]) ? category[0] : null
  const visibleGroups = Array.from(menuGroups).filter(([name]) => activeCategory === null || name === activeCategory)
  const inCart = new Map<number, number>()
  for (const line of cart) inCart.set(line.menu_item_id, (inCart.get(line.menu_item_id) ?? 0) + line.quantity)
  const cartFull = cart.length >= 30
  const composerShown = catalog !== null && canOrder

  useEffect(() => {
    const node = composerRef.current
    if (!node || typeof IntersectionObserver === 'undefined') return
    const observer = new IntersectionObserver(([entry]) => setComposerVisible(entry.isIntersecting), { threshold: 0.15 })
    observer.observe(node)
    return () => observer.disconnect()
  }, [composerShown])

  function editCartLine(line: CartLine) {
    const item = catalog?.menu.find((entry) => entry.id === line.menu_item_id)
    if (item) setEditing({ item, line })
  }

  function saveCartLine(line: Omit<CartLine, 'key'>) {
    const key = editing?.line?.key ?? ++nextCartKey.current
    setCart((current) => editing?.line
      ? current.map((entry) => entry.key === key ? { ...line, key } : entry)
      : [...current, { ...line, key }])
    setEditing(null)
  }

  function reviewOrder() {
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    composerRef.current?.scrollIntoView({ behavior: reduce ? 'auto' : 'smooth', block: 'start' })
  }

  const modeItems = [
    ...(catalog && catalog.service_mode !== 'takeaway' ? [{ value: 'dine_in', label: 'Dine-in', icon: <Utensils /> }] : []),
    ...(catalog && catalog.service_mode !== 'dine_in' ? [{ value: 'takeaway', label: 'Takeaway', icon: <ShoppingBag /> }] : []),
  ]

  const orderTitle = orderType === 'takeaway' ? 'Takeaway order' : selectedTable ? `Order for ${tableName(selectedTable.label)}` : 'New order'

  return <div className="grid grid-cols-[minmax(0,1fr)] gap-6">
    <header>
      <p className="text-[13px] text-fg-muted">Service</p>
      <h1 className={pageTitle}>Orders</h1>
      <p className={pageLead}>Pick dine-in or takeaway, tap the items, then send the order to the kitchen.</p>
    </header>

    {error && <AlertBanner variant="danger" title="Something went wrong">{error}</AlertBanner>}
    {message && <AlertBanner variant="success" title={message} dismissible onOpenChange={(open) => { if (!open) setMessage('') }} />}

    {!catalog && !error && <SkeletonGroup label="Loading tables and menu" className="grid gap-4">
      <Skeleton shape="block" height={44} radius={999} width="min(100%, 14rem)" />
      <Skeleton shape="block" height={180} radius={20} />
      <Skeleton shape="block" height={260} radius={20} />
    </SkeletonGroup>}

    {catalog && <>
      {modeItems.length > 1 && <div>
        <Tabs label="Order type" variant="pill" items={modeItems} value={orderType} onValueChange={(value) => setOrderType(value as 'dine_in' | 'takeaway')} />
      </div>}

      {orderType === 'dine_in' && <section className={`${card} grid gap-4 p-4 sm:p-5`} aria-labelledby="pick-table-title">
        <div className="flex items-baseline justify-between gap-3">
          <h2 id="pick-table-title" className="text-base font-semibold leading-6">1. Choose a table</h2>
          <span className="text-[13px] text-fg-muted">{catalog.tables.length} {catalog.tables.length === 1 ? 'table' : 'tables'}</span>
        </div>
        {catalog.tables.length === 0
          ? <EmptyState size="sm" variant="first-use" title="No tables yet" description="Ask a manager to add them." />
          : <TablePicker tables={catalog.tables} areas={catalog.areas} layout={catalog.layout} selectedId={tableId} onSelect={(id) => { setTableId(id); setMessage('') }} />}
        {selectedTable && <div className="grid gap-3 rounded-[16px] bg-subtle p-4">
          <div className="flex flex-wrap items-center justify-between gap-x-3 gap-y-2">
            <strong className="min-w-0 break-words text-base font-semibold">{tableName(selectedTable.label)}</strong>
            <Badge tone={selectedTable.visit ? 'warning' : 'success'} dot>{selectedTable.visit ? 'Occupied' : 'Free'}</Badge>
          </div>
          {selectedTable.visit
            ? <>
              <p className="text-[13px] leading-5 text-fg-muted">Guests can scan this table's QR and order on their own phones.</p>
              {tableOrders.length > 0 && <ul className="grid gap-1.5" aria-label={`Open orders for ${tableName(selectedTable.label)}`}>
                {tableOrders.map((order) => <li key={order.id} className="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 rounded-xl bg-surface px-3 py-2 text-[13px] leading-5">
                  <span className="min-w-0"><strong className="font-semibold">#{order.id}</strong> · {order.items.reduce((count, line) => count + line.quantity, 0)} items · {order.currency} {order.total}</span>
                  <Badge size="sm" tone={statusTone[order.status]}>{statusLabel[order.status]}</Badge>
                </li>)}
              </ul>}
              <div><Button variant="secondary" size="lg" disabled={busy} onClick={() => void changeVisit('close')}>Clear table</Button></div>
            </>
            : <>
              <p className="text-[13px] leading-5 text-fg-muted">Seat guests to open QR ordering for this table. You can also take their order here.</p>
              <div><Button size="lg" disabled={busy} onClick={() => void changeVisit('open')}>Seat table</Button></div>
            </>}
        </div>}
        {!selectedTable && catalog.tables.length > 0 && <p className="text-[13px] text-fg-muted">Tap a table to start its order.</p>}
      </section>}

      {canOrder && <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(20rem,24rem)]">
        <section className="grid min-w-0 gap-4" aria-labelledby="menu-title">
          <div className="flex items-baseline justify-between gap-3">
            <h2 id="menu-title" className="text-base font-semibold leading-6">{orderType === 'dine_in' ? '2. Add items' : 'Add items'}</h2>
            {cartFull && <span className="text-[13px] text-warning-text" role="status">Order is full (30 lines)</span>}
          </div>
          {catalog.menu.length === 0
            ? <EmptyState size="sm" variant="first-use" title="No menu items yet" description="Ask a manager to add available items." />
            : <>
              {menuGroups.size > 1 && <FilterChips
                aria-label="Menu category"
                multiple={false}
                all="All"
                clearLabel={false}
                value={activeCategory === null ? [] : [activeCategory]}
                onValueChange={setCategory}
                options={Array.from(menuGroups, ([name, groupItems]) => ({ value: name, label: name, count: groupItems.length }))}
              />}
              <div className="grid gap-5">
                {visibleGroups.map(([name, groupItems]) => <section className="grid gap-2" key={name} aria-label={name}>
                  <h3 className="text-sm font-semibold text-fg-muted">{name}</h3>
                  <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,15rem),1fr))] gap-2.5">
                    {groupItems.map((item) => {
                      const count = inCart.get(item.id) ?? 0
                      return <button
                        key={item.id}
                        type="button"
                        disabled={cartFull}
                        aria-label={`Add ${item.name}, ${catalog.currency} ${item.price}${count > 0 ? `, ${count} in order` : ''}`}
                        onClick={() => setEditing({ item })}
                        className={`flex min-h-16 min-w-0 items-center gap-3 rounded-[16px] p-3 text-left outline-none transition-shadow focus-visible:ring-2 focus-visible:ring-[var(--select)] focus-visible:ring-offset-2 disabled:opacity-50 ${count > 0 ? 'bg-select-soft shadow-[0_0_0_2px_var(--select)]' : 'bg-surface shadow-[var(--shadow-control)] hover:shadow-[var(--shadow-card)]'}`}
                      >
                        <span className="min-w-0 flex-1">
                          <span className="block break-words text-[15px] font-medium leading-5 text-fg">{item.name}</span>
                          <span className="mt-0.5 block text-[13px] leading-5 text-fg-muted">{item.is_drink ? 'Drink' : 'Food'} · {catalog.currency} {item.price}</span>
                        </span>
                        {count > 0 && <Badge tone="accent" variant="solid" size="md">{count}</Badge>}
                        <span className="grid size-9 shrink-0 place-items-center rounded-full bg-subtle text-fg" aria-hidden="true"><Plus size={18} /></span>
                      </button>
                    })}
                  </div>
                </section>)}
              </div>
            </>}
        </section>

        <section ref={composerRef} id="current-order" aria-labelledby="order-title" className={`${card} min-w-0 scroll-mt-4 p-4 lg:sticky lg:top-6 lg:max-h-[calc(100dvh-3rem)] lg:overflow-y-auto`}>
          <div className="grid gap-4">
            <div className="flex items-baseline justify-between gap-3">
              <h2 id="order-title" className="min-w-0 break-words text-base font-semibold leading-6">{orderTitle}</h2>
              <span className="shrink-0 text-base font-semibold tabular-nums" aria-live="polite">{catalog.currency} {total.toFixed(2)}</span>
            </div>
            {orderType === 'takeaway' && <Input
              label="Pickup name (optional)"
              value={pickupName}
              onValueChange={setPickupName}
              maxLength={100}
              placeholder="Use the order number if left blank"
            />}
            {cart.length === 0
              ? <p className="rounded-[16px] bg-subtle px-4 py-5 text-center text-[13px] leading-5 text-fg-muted">Nothing added yet. Tap a menu item to start the order.</p>
              : <ul className="grid gap-2" aria-label="Order items">
                {cart.map((line) => <li className="grid gap-2 rounded-[16px] bg-subtle p-3" key={line.key}>
                  <div className="flex items-start justify-between gap-3">
                    <div className="min-w-0">
                      <strong className="block break-words text-sm font-semibold leading-5">{line.quantity} × {line.name}</strong>
                      {line.preparation && <small className="block text-xs leading-4 text-fg-muted">{preparationLabel(line.preparation)}</small>}
                      {line.remark && <small className="block break-words text-xs leading-4 text-fg-muted">Remark: {line.remark}</small>}
                    </div>
                    <span className="shrink-0 text-sm font-medium tabular-nums">{catalog.currency} {(line.price * line.quantity).toFixed(2)}</span>
                  </div>
                  <div className="flex flex-wrap gap-2">
                    <Button size="md" variant="secondary" leadingIcon={<Pencil />} disabled={!catalog.menu.some((item) => item.id === line.menu_item_id)} onClick={() => editCartLine(line)}>Edit</Button>
                    <Button size="md" variant="ghost" leadingIcon={<Trash2 />} aria-label={`Remove ${line.name}`} onClick={() => setCart((current) => current.filter((entry) => entry.key !== line.key))}>Remove</Button>
                  </div>
                </li>)}
              </ul>}
            <Textarea
              label="Kitchen note"
              value={note}
              onValueChange={setNote}
              maxLength={1000}
              minRows={2}
              placeholder="Optional note for the whole order"
            />
          </div>
          <div className="sticky bottom-0 z-10 -mx-4 -mb-4 mt-4 grid gap-2 rounded-b-[20px] border-t border-border bg-surface px-4 pb-4 pt-3">
            <Button size="xl" className="w-full" disabled={busy || cart.length === 0} onClick={() => void placeOrder()}>
              Send order · {catalog.currency} {total.toFixed(2)}
            </Button>
          </div>
        </section>
      </div>}
    </>}

    <section className="grid gap-3" aria-labelledby="open-orders-title">
      <div className="flex items-center justify-between gap-3">
        <div className="min-w-0">
          <h2 id="open-orders-title" className="text-base font-semibold leading-6">Open orders</h2>
          <p className="text-[13px] leading-5 text-fg-muted">Updates every 10 seconds. Tap Serve on each item as it reaches the guest.</p>
        </div>
        <Button variant="secondary" leadingIcon={<RefreshCw />} onClick={() => void refreshOrders().catch((caught) => setError(caught instanceof Error ? caught.message : 'Could not refresh orders.'))}>Refresh</Button>
      </div>
      {orders.length === 0
        ? <div className={`${card} grid place-items-center p-6`}><EmptyState size="sm" variant="first-use" title="No open orders" description="New orders show up here until they are served." /></div>
        : <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,19rem),1fr))] items-start gap-3">
          {orders.map((order) => <article className={`${card} grid min-w-0 gap-3 p-4`} key={order.id}>
            <header className="flex items-start justify-between gap-3">
              <div className="min-w-0">
                <h3 className="break-words text-base font-semibold leading-6 tracking-[-0.01em]">#{order.id} · {orderDestination(order)}</h3>
                <p className="text-xs leading-4 text-fg-muted">{new Date(order.created_at).toLocaleTimeString()}{order.source === 'customer_qr' ? ' · Customer QR' : ''}</p>
              </div>
              <Badge tone={statusTone[order.status]} dot>{statusLabel[order.status]}</Badge>
            </header>
            <ServeChecklist items={order.items} takeaway={order.order_type === 'takeaway'} busyItemId={busyItemId} onServe={(item, served) => void serveItem(order, item, served)} />
            {order.note && <div className="grid gap-0.5 rounded-xl bg-warning-soft p-3 text-[13px] leading-5 text-warning-text"><strong className="font-medium">Order note</strong><span className="break-words">{order.note}</span></div>}
            {order.status === 'ready' && order.items.length > 1 && <Button size="lg" variant="secondary" className="w-full" leadingIcon={<Check />} disabled={busy} onClick={() => void markServed(order)}>
              {order.order_type === 'takeaway' ? 'Collect all' : 'Serve all'}
            </Button>}
          </article>)}
        </div>}
    </section>

    {composerShown && cart.length > 0 && !composerVisible && <div className="sticky bottom-0 z-20 -mx-4 flex items-center justify-between gap-3 border-t border-border bg-surface px-4 pb-[max(12px,env(safe-area-inset-bottom))] pt-3 md:-mx-8 md:px-8 lg:hidden">
      <p className="min-w-0 text-sm leading-5"><strong className="font-semibold tabular-nums">{itemCount} {itemCount === 1 ? 'item' : 'items'}</strong><span className="block text-fg-muted tabular-nums">{catalog.currency} {total.toFixed(2)}</span></p>
      <Button size="lg" onClick={reviewOrder}>Review order</Button>
    </div>}

    {editing && catalog && <OrderItemCustomizer
      key={`${editing.item.id}-${editing.line?.key ?? 'new'}`}
      item={editing.item}
      initial={editing.line}
      currency={catalog.currency}
      onClose={() => setEditing(null)}
      onSave={saveCartLine}
    />}
  </div>
}
