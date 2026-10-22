import { useEffect, useRef, useState } from 'react'
import { Button } from '@heroui/react'
import { ApiError, api, preparationLabel, type CustomerCatalog, type CustomerOrder, type CustomerOrderInput, type OrderItemInput, type OrderStatus, type ServiceMenuItem } from '../api'
import { OrderItemCustomizer, type CartLine } from './OrderItemCustomizer'

function newOrderKey(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(16))
  bytes[6] = (bytes[6] & 15) | 64
  bytes[8] = (bytes[8] & 63) | 128
  const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('')
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`
}

function orderItems(cart: CartLine[]): OrderItemInput[] {
  return cart.map(({ menu_item_id, quantity, preparation, remark }) => ({
    menu_item_id,
    quantity,
    ...(remark ? { remark } : {}),
    ...(preparation ? {
      size: preparation.size,
      ...(preparation.temperature ? { temperature: preparation.temperature } : {}),
      ...(preparation.sugar ? { sugar: preparation.sugar } : {}),
      ...(preparation.ice ? { ice: preparation.ice } : {}),
    } : {}),
  }))
}

const progressSteps: { status: OrderStatus, label: string }[] = [
  { status: 'placed', label: 'Received' },
  { status: 'preparing', label: 'Preparing' },
  { status: 'ready', label: 'Ready' },
  { status: 'served', label: 'Served' },
]

const progressMessages: Record<OrderStatus, string> = {
  placed: 'Your order has been received and is waiting for preparation.',
  preparing: 'Your items are being prepared.',
  ready: 'Your order is ready for staff to serve.',
  served: 'Your order has been served. Enjoy!',
}

function OrderProgress({ status }: { status: OrderStatus }) {
  const currentStep = progressSteps.findIndex((step) => step.status === status)

  return <div className="customer-progress" aria-label="Order progress">
    <div className="customer-progress-heading"><strong>Order progress</strong><span>Updates automatically</span></div>
    <div className="customer-progress-bar" role="progressbar" aria-label="Order progress" aria-valuemin={0} aria-valuemax={4} aria-valuenow={currentStep + 1} aria-valuetext={progressSteps[currentStep].label}>
      {progressSteps.map((step, index) => <span key={step.status} className={index <= currentStep ? 'complete' : ''} />)}
    </div>
    <ol className="customer-progress-steps">
      {progressSteps.map((step, index) => <li key={step.status} className={index === currentStep ? 'current' : index < currentStep ? 'complete' : ''} aria-current={index === currentStep ? 'step' : undefined}>{step.label}</li>)}
    </ol>
  </div>
}

export function CustomerOrderPage({ token }: { token: string }) {
  const [catalog, setCatalog] = useState<CustomerCatalog | null>(null)
  const [cart, setCart] = useState<CartLine[]>([])
  const [editing, setEditing] = useState<{ item: ServiceMenuItem, line?: CartLine } | null>(null)
  const [note, setNote] = useState('')
  const [order, setOrder] = useState<CustomerOrder | null>(null)
  const [loading, setLoading] = useState(true)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const nextCartKey = useRef(0)
  const storageKey = `fnb-order-${token}`
  const pendingStorageKey = `fnb-pending-order-${token}`
  const [pending, setPending] = useState<CustomerOrderInput | null>(() => {
    try {
      const saved = sessionStorage.getItem(pendingStorageKey)
      return saved ? JSON.parse(saved) as CustomerOrderInput : null
    } catch {
      sessionStorage.removeItem(pendingStorageKey)
      return null
    }
  })
  const initialPendingKey = useRef(pending?.order_key)
  const [unverifiedKey, setUnverifiedKey] = useState<string | null>(null)

  useEffect(() => {
    let active = true
    void api.csrf().then(async () => {
      if (!active) return
      const savedKey = sessionStorage.getItem(storageKey) ?? initialPendingKey.current
      const menuRequest = api.customerCatalog(token).then((menu) => {
        if (active) setCatalog(menu)
      }).catch((caught) => {
        if (active && !savedKey) setError(caught instanceof Error ? caught.message : 'Could not load this table menu.')
      })
      const orderRequest = savedKey ? (async () => {
        try {
          const savedOrder = await api.customerOrderStatus(token, savedKey)
          if (active) {
            sessionStorage.setItem(storageKey, savedKey)
            sessionStorage.removeItem(pendingStorageKey)
            setPending(null)
            setOrder(savedOrder)
          }
        } catch (caught) {
          if (active && !initialPendingKey.current && caught instanceof ApiError && caught.status === 404) sessionStorage.removeItem(storageKey)
          else if (active && !initialPendingKey.current) setUnverifiedKey(savedKey)
        }
      })() : Promise.resolve()
      await Promise.all([menuRequest, orderRequest])
    }).catch((caught) => {
      if (active) setError(caught instanceof Error ? caught.message : 'Could not load this table menu.')
    }).finally(() => { if (active) setLoading(false) })
    return () => { active = false }
  }, [token, storageKey, pendingStorageKey])

  useEffect(() => {
    if (!order || order.status === 'served') return
    const timer = window.setInterval(() => {
      const key = sessionStorage.getItem(storageKey)
      if (key) void api.customerOrderStatus(token, key).then(setOrder).catch(() => {})
    }, 10000)
    return () => window.clearInterval(timer)
  }, [order, token, storageKey])

  useEffect(() => {
    if (catalog?.table.visit_open !== false || order) return
    const timer = window.setInterval(() => {
      void api.customerCatalog(token).then(setCatalog).catch(() => {})
    }, 5000)
    return () => window.clearInterval(timer)
  }, [catalog?.table.visit_open, order, token])

  function saveLine(line: Omit<CartLine, 'key'>) {
    const key = editing?.line?.key ?? ++nextCartKey.current
    setCart((current) => editing?.line
      ? current.map((entry) => entry.key === key ? { ...line, key } : entry)
      : [...current, { ...line, key }])
    setEditing(null)
  }

  async function submitOrder() {
    if ((!catalog && !pending) || (!pending && (cart.length === 0 || !catalog?.table.visit_open)) || busy) return
    setBusy(true)
    setError('')
    const attempt = pending ?? {
      order_key: newOrderKey(),
      expected_total: total.toFixed(2),
      note: note.trim() || null,
      items: orderItems(cart),
    }
    sessionStorage.setItem(pendingStorageKey, JSON.stringify(attempt))
    setPending(attempt)
    try {
      const placed = await api.placeCustomerOrder(token, attempt)
      sessionStorage.setItem(storageKey, attempt.order_key)
      sessionStorage.removeItem(pendingStorageKey)
      setPending(null)
      setOrder(placed)
      setCart([])
      setNote('')
      window.scrollTo({ top: 0, behavior: 'smooth' })
    } catch (caught) {
      if (caught instanceof ApiError && caught.status === 422) {
        sessionStorage.removeItem(pendingStorageKey)
        setPending(null)
        try {
          const fresh = await api.customerCatalog(token)
          setCatalog(fresh)
          setCart((current) => current.map((line) => {
            const item = fresh.menu.find((entry) => entry.id === line.menu_item_id)
            return item ? { ...line, name: item.name, price: Number(item.price) } : line
          }))
        } catch { /* Keep the order visible so the customer can retry. */ }
      }
      if (!(caught instanceof ApiError && caught.status === 422)) {
        try {
          const placed = await api.customerOrderStatus(token, attempt.order_key)
          sessionStorage.setItem(storageKey, attempt.order_key)
          sessionStorage.removeItem(pendingStorageKey)
          setPending(null)
          setOrder(placed)
          return
        } catch { /* Retry uses the same order key and items. */ }
      }
      setError(caught instanceof Error ? caught.message : 'Could not send your order. Please try again.')
    } finally { setBusy(false) }
  }

  async function startAnotherOrder() {
    sessionStorage.removeItem(storageKey)
    setOrder(null)
    setError('')
    try {
      const fresh = await api.customerCatalog(token)
      setCatalog(fresh)
    } catch (caught) { setError(caught instanceof Error ? caught.message : 'Could not refresh table.') }
  }

  const groups = new Map<string, ServiceMenuItem[]>()
  for (const item of catalog?.menu ?? []) {
    const group = groups.get(item.category) ?? []
    group.push(item)
    groups.set(item.category, group)
  }
  const total = cart.reduce((sum, line) => sum + line.price * line.quantity, 0)
  const count = cart.reduce((sum, line) => sum + line.quantity, 0)

  async function checkSavedOrder() {
    if (!unverifiedKey || busy) return
    setBusy(true)
    try {
      setOrder(await api.customerOrderStatus(token, unverifiedKey))
      setUnverifiedKey(null)
      setError('')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not check your order.')
    } finally { setBusy(false) }
  }

  return <div className="customer-page">
    <header className="customer-header"><div className="customer-brand">F&B</div><div><strong>{catalog?.business_name ?? 'Table ordering'}</strong><span>{catalog ? `Table ${catalog.table.label}` : 'Order from your table'}</span></div></header>
    <main className="customer-main">
      {loading && <div className="customer-card" role="status">Loading your menu…</div>}
      {error && <div className="customer-error" role="alert">{error}</div>}
      {!loading && !catalog && !order && !pending && !unverifiedKey && <div className="customer-card"><h1>Menu unavailable</h1><p>Ask a staff member for help with this table QR.</p></div>}
      {order && <section className="customer-card customer-success" aria-live="polite">
        <span className="customer-success-icon" aria-hidden="true">✓</span>
        <p className="eyebrow">ORDER SENT</p>
        <h1>Order #{order.id}</h1>
        <p className="customer-progress-message">{progressMessages[order.status]}</p>
        <OrderProgress status={order.status} />
        <p className="customer-order-total">Menu subtotal: {order.currency} {order.total}</p>
        <p>Staff will handle payment at the table. Ask them if you need any help.</p>
        <Button onPress={() => void startAnotherOrder()}>Order more</Button>
      </section>}
      {!order && (pending || unverifiedKey) && <section className="customer-card customer-success" role="status">
        <h1>Checking your order</h1>
        <p>We could not confirm whether your order reached the kitchen. Retry safely with the same order number, or ask staff for help.</p>
        <Button isDisabled={busy} onPress={() => void (pending ? submitOrder() : checkSavedOrder())}>{busy ? 'Checking…' : 'Check or retry order'}</Button>
      </section>}
      {catalog && !order && !pending && !unverifiedKey && !catalog.table.visit_open && <section className="customer-card"><h1>Ask staff to seat your table</h1><p>Once staff seat your table, the menu will open here automatically. Everyone can use this same QR on their own phone.</p><Button variant="secondary" onPress={() => void api.customerCatalog(token).then(setCatalog).catch((caught) => setError(caught instanceof Error ? caught.message : 'Could not refresh table.'))}>Refresh table</Button></section>}
      {catalog && !order && !pending && !unverifiedKey && catalog.table.visit_open && <>
        <section className="customer-intro"><p className="eyebrow">TABLE {catalog.table.label}</p><h1>What sounds good?</h1><p>Choose your items and send them straight to the kitchen.</p></section>
        {Array.from(groups, ([name, items]) => <section className="customer-category" key={name}>
          <h2>{name}</h2>
          <div className="customer-items">{items.map((item) => <article className="customer-item" key={item.id}>
            <div className="customer-item-main">
              {item.image_url && <img src={item.image_url} alt="" loading="lazy" />}
              <div><h3>{item.name}</h3>{item.description && <p className="customer-item-description">{item.description}</p>}<p>{item.is_drink ? 'Drink' : 'Food'} · {catalog.currency} {item.price}</p></div>
            </div>
            <Button variant="secondary" isDisabled={cart.length >= 30} onPress={() => setEditing({ item })}>Add +</Button>
          </article>)}</div>
        </section>)}
        {catalog.menu.length === 0 && <div className="customer-card">The menu is empty right now. Please ask a staff member.</div>}
        {cart.length > 0 && <section className="customer-card customer-cart" id="customer-cart">
          <h2>Your order <span>{count} items</span></h2>
          {cart.map((line) => <div className="customer-cart-line" key={line.key}>
            <div><strong>{line.quantity} × {line.name}</strong><small>{line.preparation && preparationLabel(line.preparation)}{line.remark && ` · ${line.remark}`}</small></div>
            <div><span>{catalog.currency} {(line.price * line.quantity).toFixed(2)}</span><div className="customer-line-actions"><button type="button" onClick={() => { const item = catalog.menu.find((entry) => entry.id === line.menu_item_id); if (item) setEditing({ item, line }) }}>Edit</button><button type="button" onClick={() => setCart((current) => current.filter((entry) => entry.key !== line.key))}>Remove</button></div></div>
          </div>)}
          <label className="field customer-note">Note for the kitchen (optional)<textarea value={note} onChange={(event) => setNote(event.target.value)} maxLength={1000} rows={3} placeholder="Anything the kitchen should know?" /></label>
          <div className="customer-total"><span>Menu subtotal</span><strong>{catalog.currency} {total.toFixed(2)}</strong></div>
          <p className="customer-payment-note">Service charge and tax, if applicable, are calculated by staff at checkout. No online payment is collected here.</p>
          <Button isDisabled={busy} onPress={() => void submitOrder()}>{busy ? 'Sending…' : 'Send order to kitchen'}</Button>
        </section>}
      </>}
    </main>
    {catalog && !order && catalog.table.visit_open && cart.length > 0 && <div className="customer-sticky"><span>{count} items · {catalog.currency} {total.toFixed(2)}</span><a href="#customer-cart">Review order</a></div>}
    {editing && catalog && <OrderItemCustomizer key={`${editing.item.id}-${editing.line?.key ?? 'new'}`} item={editing.item} initial={editing.line} currency={catalog.currency} onClose={() => setEditing(null)} onSave={saveLine} />}
  </div>
}
