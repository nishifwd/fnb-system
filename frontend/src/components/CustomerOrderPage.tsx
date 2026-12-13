import { useEffect, useRef, useState, type FormEvent } from 'react'
import { motion, useReducedMotion } from 'motion/react'
import { Check, CreditCard, MessageCircle, Pencil, Plus, RefreshCw, Trash2, Utensils } from 'lucide-react'
import { ApiError, api, preparationLabel, type CustomerCatalog, type CustomerOrder, type CustomerOrderInput, type OrderItemInput, type OrderStatus, type ServiceMenuItem, tableName } from '../api'
import { brandStyle } from '../brand'
import { OrderItemCustomizer, type CartLine } from './OrderItemCustomizer'
import { Receipt } from './Receipt'
import { Sheet } from './Sheet'
import { receiptOfOrder } from '../receiptData'
import { AlertBanner } from './uistacks/alert-banner'
import { Badge } from './uistacks/badge'
import { Button } from './uistacks/button'
import { EmptyState } from './uistacks/empty-state'
import { FilterChips } from './uistacks/filter-chips'
import { Input } from './uistacks/input'
import { Skeleton, SkeletonGroup } from './uistacks/skeleton'
import { Textarea } from './uistacks/textarea'
import { card } from './ui'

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

const maxCartLines = 30
const focusRing = 'outline-none focus-visible:ring-2 focus-visible:ring-[var(--select)] focus-visible:ring-offset-2 focus-visible:ring-offset-[var(--bg)]'
const barBottom = 'max(12px,env(safe-area-inset-bottom))'

function OrderProgress({ status }: { status: OrderStatus }) {
  const current = progressSteps.findIndex((step) => step.status === status)

  return <div aria-label="Order progress" role="group">
    <div className="mb-4 flex flex-wrap items-baseline justify-between gap-x-3 gap-y-0.5">
      <strong className="text-sm font-semibold">Order progress</strong>
      <span className="text-xs text-fg-muted">Updates automatically</span>
    </div>
    <ol className="grid grid-cols-4">
      {progressSteps.map((step, index) => {
        const done = index < current || (index === current && status === 'served')
        const active = index === current && !done
        return <li key={step.status} aria-current={active ? 'step' : undefined} className="relative flex min-w-0 flex-col items-center gap-2 text-center">
          {index > 0 && <span aria-hidden="true" className={`absolute left-[-50%] right-[50%] top-[13px] h-0.5 ${index <= current ? 'bg-select' : 'bg-track'}`} />}
          <span aria-hidden="true" className={`relative z-10 grid size-7 place-items-center rounded-full ${done ? 'bg-select text-[var(--primary-fg)]' : active ? 'bg-surface shadow-[0_0_0_2px_var(--select)]' : 'bg-subtle text-fg-subtle shadow-[var(--shadow-control)]'}`}>
            {done && <Check size={16} strokeWidth={2.6} />}
            {active && <span className="size-2.5 rounded-full bg-select motion-safe:animate-pulse" />}
          </span>
          <span className={`block w-full break-words text-[12px] leading-4 ${active ? 'font-semibold text-fg' : done ? 'font-medium text-fg' : 'text-fg-muted'}`}>
            {step.label}
            <span className="sr-only">{done ? ' (done)' : active ? ' (current step)' : ' (not yet)'}</span>
          </span>
        </li>
      })}
    </ol>
  </div>
}

/** The guest's choice after ordering: pay on their phone through Billplz, or leave it for the counter. */
function PayChoice({ token, orderKey }: { token: string, orderKey: string }) {
  const [asking, setAsking] = useState(false)
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')

  async function pay(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    setBusy(true)
    setProblem('')
    try {
      const { url } = await api.payOnline(token, orderKey, { name: String(form.get('name')).trim(), contact: String(form.get('contact')).trim() })
      window.location.assign(url)
    } catch (caught) {
      setProblem(caught instanceof Error ? caught.message : 'Could not start the payment.')
      setBusy(false)
    }
  }

  return <section className="grid gap-3 rounded-[16px] bg-subtle p-4" aria-labelledby="pay-choice-title">
    <h2 id="pay-choice-title" className="text-base font-semibold leading-6">How would you like to pay?</h2>
    {!asking && <>
      <Button size="xl" className="w-full" leadingIcon={<CreditCard />} onClick={() => setAsking(true)}>Pay now</Button>
      <p className="text-[13px] leading-5 text-fg-muted">Or pay at the counter. Staff will take care of it.</p>
    </>}
    {asking && <form className="grid gap-3" onSubmit={(event) => void pay(event)}>
      <Input size="xl" label="Your name" name="name" required maxLength={100} autoComplete="name" />
      <Input size="xl" label="Phone or email" name="contact" required maxLength={100} autoComplete="email" placeholder="012-345 6789 or you@example.com" />
      {problem && <AlertBanner variant="danger" title="Could not start the payment">{problem}</AlertBanner>}
      <Button type="submit" size="xl" className="w-full" loading={busy} disabled={busy}>{busy ? 'Opening Billplz…' : 'Continue to payment'}</Button>
      <Button variant="ghost" size="xl" className="w-full" disabled={busy} onClick={() => { setAsking(false); setProblem('') }}>Back</Button>
    </form>}
  </section>
}

function MenuTile({ item, currency, count, disabled, onChoose }: { item: ServiceMenuItem, currency: string, count: number, disabled: boolean, onChoose: () => void }) {
  return <button
    type="button"
    disabled={disabled}
    onClick={onChoose}
    aria-label={`${item.name}, ${item.is_drink ? 'drink' : 'food'}, ${currency} ${item.price}${count > 0 ? `, ${count} in your order` : ''}. Tap to add`}
    className={`relative flex min-w-0 flex-col overflow-hidden rounded-[18px] bg-surface text-left transition-[box-shadow,transform] disabled:opacity-50 motion-safe:active:scale-[0.98] ${focusRing} ${count > 0 ? 'shadow-[0_0_0_2px_var(--select)]' : 'shadow-[var(--shadow-card)]'}`}
  >
    {item.image_url && <img src={item.image_url} alt="" loading="lazy" className="aspect-[5/4] w-full bg-subtle object-cover" />}
    {count > 0 && <span className="absolute right-2.5 top-2.5"><Badge tone="accent" variant="solid" size="lg">{count}</Badge></span>}
    <span className={`flex min-w-0 flex-1 flex-col gap-1 p-3 ${!item.image_url && count > 0 ? 'pr-12' : ''}`}>
      <span className="block break-words text-[15px] font-semibold leading-5 text-fg">{item.name}</span>
      <span className="text-[12px] leading-4 text-fg-muted">{item.is_drink ? 'Drink' : 'Food'}</span>
      {item.description && <span className="line-clamp-2 break-words text-[13px] leading-5 text-fg-muted">{item.description}</span>}
      <span className="mt-auto flex items-center justify-between gap-2 pt-2">
        <span className="min-w-0 break-words text-[15px] font-semibold tabular-nums text-fg">{currency} {item.price}</span>
        <span className="grid size-9 shrink-0 place-items-center rounded-full bg-select text-[var(--primary-fg)]" aria-hidden="true"><Plus size={18} /></span>
      </span>
    </span>
  </button>
}

function PageSkeleton({ returning }: { returning: boolean }) {
  return <SkeletonGroup label={returning ? 'Confirming your payment' : 'Loading your menu'} className="grid gap-5">
    <div className="grid gap-2">
      <Skeleton width="30%" height={12} />
      <Skeleton width="min(100%, 14rem)" height={28} />
    </div>
    <div className="flex gap-2">
      <Skeleton shape="block" height={32} width={56} radius={999} />
      <Skeleton shape="block" height={32} width={88} radius={999} />
      <Skeleton shape="block" height={32} width={72} radius={999} />
    </div>
    <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,9.5rem),1fr))] gap-2.5">
      {[0, 1, 2, 3].map((index) => <Skeleton key={index} shape="block" height={220} radius={18} />)}
    </div>
  </SkeletonGroup>
}

export function CustomerOrderPage({ token }: { token: string }) {
  const [catalog, setCatalog] = useState<CustomerCatalog | null>(null)
  const [cart, setCart] = useState<CartLine[]>([])
  const [editing, setEditing] = useState<{ item: ServiceMenuItem, line?: CartLine } | null>(null)
  const [note, setNote] = useState('')
  const [order, setOrder] = useState<CustomerOrder | null>(null)
  const [loading, setLoading] = useState(true)
  const [busy, setBusy] = useState(false)
  const [refreshing, setRefreshing] = useState(false)
  const [error, setError] = useState('')
  const [category, setCategory] = useState<string[]>([])
  const [reviewing, setReviewing] = useState(false)
  const [returning] = useState(() => new URLSearchParams(window.location.search).has('order'))
  const reduce = useReducedMotion()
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
    let applied: string[] = []
    void api.chatInfo().then(({ brand_color }) => {
      if (!active || !/^#[0-9a-f]{6}$/i.test(brand_color)) return
      const vars = brandStyle(brand_color) as Record<string, string>
      applied = Object.keys(vars)
      for (const [name, value] of Object.entries(vars)) document.documentElement.style.setProperty(name, value)
    }).catch(() => {})
    return () => {
      active = false
      for (const name of applied) document.documentElement.style.removeProperty(name)
    }
  }, [])

  useEffect(() => {
    let active = true
    void api.csrf().then(async () => {
      if (!active) return
      // Coming back from Billplz: the address names the order and carries Billplz's signed result.
      const back = new URLSearchParams(window.location.search)
      const returnedKey = back.get('order')
      if (returnedKey) {
        const signed = Object.fromEntries([...back].filter(([name]) => name.startsWith('billplz[')))
        window.history.replaceState(null, '', window.location.pathname)
        sessionStorage.setItem(storageKey, returnedKey)
        if (signed['billplz[x_signature]']) await api.confirmOnlinePayment(token, returnedKey, signed).catch(() => {})
      }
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
    if (!order || order.receipt) return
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
      setReviewing(false)
      window.scrollTo({ top: 0, behavior: reduce ? 'auto' : 'smooth' })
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
          setReviewing(false)
          return
        } catch { /* Retry uses the same order key and items. */ }
        setReviewing(false)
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

  async function refreshTable() {
    setRefreshing(true)
    try {
      setCatalog(await api.customerCatalog(token))
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not refresh table.')
    } finally { setRefreshing(false) }
  }

  const groups = new Map<string, ServiceMenuItem[]>()
  for (const item of catalog?.menu ?? []) {
    const group = groups.get(item.category) ?? []
    group.push(item)
    groups.set(item.category, group)
  }
  const total = cart.reduce((sum, line) => sum + line.price * line.quantity, 0)
  const count = cart.reduce((sum, line) => sum + line.quantity, 0)
  const activeCategory = category[0] !== undefined && groups.has(category[0]) ? category[0] : null
  const visibleGroups = Array.from(groups).filter(([name]) => activeCategory === null || name === activeCategory)
  const inCart = new Map<number, number>()
  for (const line of cart) inCart.set(line.menu_item_id, (inCart.get(line.menu_item_id) ?? 0) + line.quantity)
  const cartFull = cart.length >= maxCartLines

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

  function editLine(line: CartLine) {
    const item = catalog?.menu.find((entry) => entry.id === line.menu_item_id)
    if (item) setEditing({ item, line })
  }

  function removeLine(key: number) {
    if (cart.length === 1) setReviewing(false)
    setCart((current) => current.filter((entry) => entry.key !== key))
  }

  const checking = !order && (pending !== null || unverifiedKey !== null)
  const unavailable = !loading && !catalog && !order && !checking
  const seated = catalog !== null && !order && !checking && catalog.table.visit_open
  const waitingForSeat = catalog !== null && !order && !checking && !catalog.table.visit_open
  const reviewOpen = reviewing && cart.length > 0 && !editing && catalog?.table.visit_open === true && !order && !unverifiedKey && (pending === null || busy)
  const barShown = seated && cart.length > 0 && !reviewOpen && !editing
  const businessName = catalog?.business_name ?? 'Table ordering'
  const businessInitial = catalog ? Array.from(catalog.business_name.trim())[0]?.toUpperCase() ?? 'F' : 'F'

  return <div className="min-h-dvh bg-canvas text-fg">
    <header className="border-b border-border bg-surface pt-[env(safe-area-inset-top)]">
      <div className="mx-auto flex w-full max-w-[720px] items-center gap-3 px-4 py-3">
        <div className="grid size-10 shrink-0 place-items-center rounded-xl bg-select text-[15px] font-semibold text-[var(--primary-fg)]" aria-hidden="true">{catalog ? businessInitial : 'F&B'}</div>
        <div className="min-w-0">
          <p className="truncate text-base font-semibold leading-5">{businessName}</p>
          <p className="truncate text-[13px] leading-5 text-fg-muted">{catalog ? tableName(catalog.table.label) : 'Order from your table'}</p>
        </div>
      </div>
    </header>

    <main className="mx-auto grid w-full max-w-[720px] grid-cols-[minmax(0,1fr)] gap-5 px-4 pb-[calc(9rem+env(safe-area-inset-bottom))] pt-5">
      {loading && <PageSkeleton returning={returning} />}

      {error && !unavailable && !reviewOpen && <AlertBanner variant="danger" title="Something went wrong">{error}</AlertBanner>}

      {unavailable && <div className={`${card} grid justify-items-center gap-4 p-6`}>
        <EmptyState variant="error" title="Menu unavailable" description={error || 'This table link is not working right now.'}>Ask a staff member for help with this table QR.</EmptyState>
        <Button variant="secondary" size="xl" leadingIcon={<RefreshCw />} onClick={() => window.location.reload()}>Try again</Button>
      </div>}

      {order && <>
        <section className={`${card} grid gap-5 p-4 min-[360px]:p-5`} aria-labelledby="order-title">
          <div className="flex items-center gap-3">
            <span className="grid size-11 shrink-0 place-items-center rounded-full bg-success-soft text-success-text" aria-hidden="true"><Check size={22} strokeWidth={2.4} /></span>
            <div className="min-w-0">
              <p className="text-[13px] font-medium leading-5 text-success-text">Order sent to the kitchen</p>
              <h1 id="order-title" className="break-words text-[22px] font-semibold leading-7 tracking-[-0.02em]">Order #{order.id}</h1>
            </div>
          </div>
          <p className="rounded-[16px] bg-subtle px-4 py-3 text-sm leading-5" aria-live="polite">{progressMessages[order.status]}</p>
          <OrderProgress status={order.status} />
          <div className="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-0.5 border-t border-border pt-4">
            <span className="text-sm text-fg-muted">Menu subtotal</span>
            <strong className="text-base font-semibold tabular-nums">{order.currency} {order.total}</strong>
          </div>
          {order.can_pay_online && <PayChoice token={token} orderKey={sessionStorage.getItem(storageKey) ?? ''} />}
          {!order.receipt && !order.can_pay_online && <p className="rounded-[16px] bg-subtle px-4 py-3 text-[13px] leading-5 text-fg-muted">Staff will handle payment at the table. Ask them if you need any help.</p>}
          <Button variant="secondary" size="xl" className="w-full" leadingIcon={<Plus />} onClick={() => void startAnotherOrder()}>Order more</Button>
        </section>
        {order.receipt && <section className="grid gap-3" aria-labelledby="receipt-title">
          <h2 id="receipt-title" className="text-base font-semibold leading-6">Your receipt</h2>
          <Receipt data={receiptOfOrder(order.receipt)} />
        </section>}
      </>}

      {checking && <section className={`${card} grid justify-items-center gap-4 p-6`} role="status">
        <EmptyState variant="first-use" title={busy && pending ? 'Sending your order' : 'Checking your order'} description={busy && pending ? 'Hold on while we send it to the kitchen.' : 'We could not confirm whether your order reached the kitchen. Retry safely with the same order number, or ask staff for help.'} />
        <Button size="xl" className="w-full max-w-xs" loading={busy} disabled={busy} onClick={() => void (pending ? submitOrder() : checkSavedOrder())}>{busy ? 'Checking…' : 'Check or retry order'}</Button>
      </section>}

      {waitingForSeat && <section className={`${card} grid justify-items-center gap-4 p-6`}>
        <EmptyState variant="first-use" title="Ask staff to seat your table" description="Once staff seat your table, the menu will open here automatically. Everyone can use this same QR on their own phone.">
          <span aria-live="polite">Checking every few seconds.</span>
        </EmptyState>
        <Button variant="secondary" size="xl" className="w-full max-w-xs" leadingIcon={<RefreshCw />} loading={refreshing} disabled={refreshing} onClick={() => void refreshTable()}>Refresh table</Button>
      </section>}

      {seated && catalog && <>
        <section aria-labelledby="menu-title" className="grid gap-1">
          <p className="text-[13px] font-medium leading-5 text-select-text">{tableName(catalog.table.label)}</p>
          <h1 id="menu-title" className="text-[26px] font-semibold leading-8 tracking-[-0.02em]">What sounds good?</h1>
          <p className="text-sm leading-5 text-fg-muted">Choose your items and send them straight to the kitchen.</p>
        </section>

        {catalog.menu.length === 0
          ? <div className={`${card} grid place-items-center p-6`}><EmptyState variant="first-use" title="The menu is empty right now" description="Please ask a staff member." /></div>
          : <>
            {groups.size > 1 && <div className="-m-2 overflow-x-auto p-2">
              <FilterChips
                aria-label="Menu category"
                multiple={false}
                all="All"
                clearLabel={false}
                className="[&_button]:relative [&_button]:after:absolute [&_button]:after:inset-x-0 [&_button]:after:-inset-y-1.5 [&_button]:after:content-['']"
                value={activeCategory === null ? [] : [activeCategory]}
                onValueChange={setCategory}
                options={Array.from(groups, ([name, groupItems]) => ({ value: name, label: name, count: groupItems.length }))}
              />
            </div>}
            {cartFull && <p className="rounded-xl bg-warning-soft px-3 py-2 text-[13px] leading-5 text-warning-text" role="status">Your order is full ({maxCartLines} lines). Place it, then order more.</p>}
            <div className="grid gap-6">
              {visibleGroups.map(([name, items]) => <section className="grid gap-3" key={name} aria-label={name}>
                <h2 className="flex items-center gap-2 text-base font-semibold leading-6"><Utensils size={16} className="shrink-0 text-fg-muted" aria-hidden="true" /><span className="min-w-0 break-words">{name}</span></h2>
                <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,9.5rem),1fr))] gap-2.5">
                  {items.map((item) => <MenuTile key={item.id} item={item} currency={catalog.currency} count={inCart.get(item.id) ?? 0} disabled={cartFull} onChoose={() => setEditing({ item })} />)}
                </div>
              </section>)}
            </div>
          </>}
      </>}
    </main>

    {barShown && catalog && <motion.div
      initial={reduce ? { opacity: 0 } : { y: 24, opacity: 0 }}
      animate={{ y: 0, opacity: 1 }}
      transition={{ type: 'spring', stiffness: 420, damping: 38 }}
      className="fixed inset-x-0 bottom-0 z-30 border-t border-border bg-surface"
    >
      <div className="mx-auto flex w-full max-w-[720px] items-center justify-between gap-3 px-4 pt-3" style={{ paddingBottom: barBottom }}>
        <p className="min-w-0 text-sm leading-5" aria-live="polite">
          <strong className="block font-semibold tabular-nums">{count} {count === 1 ? 'item' : 'items'}</strong>
          <span className="block truncate text-fg-muted tabular-nums">{catalog.currency} {total.toFixed(2)}</span>
        </p>
        <Button size="xl" onClick={() => setReviewing(true)}>Review order</Button>
      </div>
    </motion.div>}

    {!editing && !reviewOpen && <a
      href={`/chat?table=${encodeURIComponent(token)}`}
      className={`fixed right-4 z-20 inline-flex min-h-11 items-center justify-center gap-2 rounded-full bg-surface px-4 text-sm font-medium text-fg shadow-[var(--shadow-card)] transition-[bottom] motion-reduce:transition-none max-[359px]:size-11 max-[359px]:px-0 ${focusRing}`}
      style={{ bottom: barShown ? `calc(${barBottom} + 73px)` : `calc(${barBottom} + 4px)` }}
    >
      <MessageCircle size={18} aria-hidden="true" />
      <span className="max-[359px]:sr-only">Ask us a question</span>
    </a>}

    {catalog && <Sheet
      open={reviewOpen}
      title="Your order"
      description={`${tableName(catalog.table.label)} · ${count} ${count === 1 ? 'item' : 'items'}`}
      onClose={() => setReviewing(false)}
      focusField={false}
      footer={<div className="grid w-full gap-3">
        <div className="flex items-baseline justify-between gap-3">
          <span className="text-sm text-fg-muted">Menu subtotal</span>
          <strong className="text-lg font-semibold tabular-nums">{catalog.currency} {total.toFixed(2)}</strong>
        </div>
        <Button size="xl" className="w-full" loading={busy} disabled={busy} onClick={() => void submitOrder()}>{busy ? 'Sending…' : 'Place order'}</Button>
      </div>}
    >
      <div className="grid gap-5">
        {error && <AlertBanner variant="danger" title="Could not send your order">{error}</AlertBanner>}
        <ul className="grid gap-2" aria-label="Items in your order">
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
              <Button size="lg" className="min-h-11" variant="secondary" leadingIcon={<Pencil />} aria-label={`Edit ${line.name}`} disabled={!catalog.menu.some((item) => item.id === line.menu_item_id)} onClick={() => editLine(line)}>Edit</Button>
              <Button size="lg" className="min-h-11" variant="ghost" leadingIcon={<Trash2 />} aria-label={`Remove ${line.name}`} onClick={() => removeLine(line.key)}>Remove</Button>
            </div>
          </li>)}
        </ul>
        <div><Button variant="ghost" size="lg" className="min-h-11" leadingIcon={<Plus />} onClick={() => setReviewing(false)}>Add more items</Button></div>
        <Textarea
          label="Note for the kitchen (optional)"
          value={note}
          onValueChange={setNote}
          maxLength={1000}
          minRows={3}
          placeholder="Anything the kitchen should know?"
        />
        <p className="text-[13px] leading-5 text-fg-muted">Service charge and tax, if applicable, are calculated at checkout. Nothing is charged until you pay.</p>
      </div>
    </Sheet>}

    {editing && catalog && <OrderItemCustomizer key={`${editing.item.id}-${editing.line?.key ?? 'new'}`} item={editing.item} initial={editing.line} currency={catalog.currency} onClose={() => setEditing(null)} onSave={saveLine} />}
  </div>
}
