import { useEffect, useState } from 'react'
import { Check, Clock, RefreshCw } from 'lucide-react'
import { api, orderDestination, type OrderLine, type OrderStatus, type ServiceOrder } from '../api'
import { KitchenChecklist } from './KitchenChecklist'
import { OrderItemList } from './OrderItemList'
import { AlertBanner } from './uistacks/alert-banner'
import { Badge } from './uistacks/badge'
import { Button } from './uistacks/button'
import { EmptyState } from './uistacks/empty-state'
import { StatusIcon, type WorkflowStatus } from './uistacks/status-icon'
import { Tabs } from './uistacks/tabs'
import { card, pageLead, pageTitle } from './ui'

type Station = 'food' | 'drinks'
type Ticket = { order: ServiceOrder, items: OrderLine[], status: OrderStatus }

const lanes = [
  { status: 'placed', title: 'To start', hint: 'Oldest order first.', icon: 'todo' },
  { status: 'preparing', title: 'In progress', hint: 'Tick each item as it is made.', icon: 'in-progress' },
  { status: 'ready', title: 'Ready', hint: 'Oldest ready order first for pickup or service.', icon: 'done' },
] as const satisfies readonly { status: OrderStatus, title: string, hint: string, icon: WorkflowStatus }[]

/** Lines can be ticked one by one, so the ticket is ready only when every line is. A line a waiter already served counts as made. */
function stationStatus(items: OrderLine[]): OrderStatus {
  if (items.every((item) => item.status === 'ready' || item.status === 'served')) return 'ready'
  if (items.every((item) => item.status === 'placed')) return 'placed'
  return 'preparing'
}

function stationTickets(orders: ServiceOrder[], station: Station): Ticket[] {
  return orders.flatMap((order) => {
    const items = order.items.filter((item) => item.is_drink === (station === 'drinks'))
    // Once a waiter has served every line of a ticket it is finished and leaves the board.
    if (!items.length || items.every((item) => item.status === 'served')) return []
    return [{ order, items, status: stationStatus(items) }]
  }).sort((first, second) =>
    new Date(first.order.created_at).getTime() - new Date(second.order.created_at).getTime()
    || first.order.id - second.order.id,
  )
}

function waitLabel(createdAt: string, now: number): string {
  const minutes = Math.max(0, Math.floor((now - new Date(createdAt).getTime()) / 60000))
  return minutes < 1 ? 'Just now' : `${minutes} min ago`
}

export function KitchenOrders() {
  const [station, setStation] = useState<Station>('food')
  const [orders, setOrders] = useState<ServiceOrder[]>([])
  const [busyId, setBusyId] = useState<number | null>(null)
  const [error, setError] = useState('')
  const [now, setNow] = useState(() => Date.now())

  async function refresh() {
    setOrders(await api.orders())
    setError('')
    setNow(() => Date.now())
  }

  useEffect(() => {
    let active = true
    const load = () => { void api.orders().then((next) => { if (active) { setOrders(next); setError(''); setNow(Date.now()) } }).catch((caught) => { if (active) setError(caught instanceof Error ? caught.message : 'Could not load orders.') }) }
    load()
    const timer = window.setInterval(load, 10000)
    return () => { active = false; window.clearInterval(timer) }
  }, [])

  const [busyItemId, setBusyItemId] = useState<number | null>(null)

  async function toggleItem(order: ServiceOrder, item: OrderLine) {
    const next = item.status === 'ready' ? 'preparing' : 'ready'
    setBusyItemId(item.id)
    setError('')
    setOrders((current) => current.map((entry) => entry.id === order.id ? { ...entry, items: entry.items.map((line) => line.id === item.id ? { ...line, status: next } : line) } : entry))
    try {
      const updated = await api.updateItemStatus(order.id, item.id, next)
      setOrders((current) => current.map((entry) => entry.id === updated.id ? updated : entry))
    } catch (caught) {
      await refresh().catch(() => {})
      setError(caught instanceof Error ? caught.message : 'Could not update this item.')
    } finally { setBusyItemId(null) }
  }

  async function advance(ticket: Ticket) {
    setBusyId(ticket.order.id)
    setError('')
    try {
      const updated = await api.updateStationStatus(ticket.order.id, station, ticket.status === 'placed' ? 'preparing' : 'ready')
      setOrders((current) => current.map((entry) => entry.id === updated.id ? updated : entry))
    } catch (caught) {
      await refresh().catch(() => {})
      setError(caught instanceof Error ? caught.message : 'Could not update this ticket.')
    } finally { setBusyId(null) }
  }

  const foodTickets = stationTickets(orders, 'food')
  const drinkTickets = stationTickets(orders, 'drinks')
  const tickets = station === 'food' ? foodTickets : drinkTickets
  const activeCount = tickets.filter((ticket) => ticket.status !== 'ready').length

  const stationItems = (['food', 'drinks'] as const).map((option) => ({
    value: option,
    label: option === 'food' ? 'Kitchen · Food' : 'Bar · Drinks',
    count: (option === 'food' ? foodTickets : drinkTickets).filter((ticket) => ticket.status !== 'ready').length,
  }))

  return <div className="grid grid-cols-[minmax(0,1fr)] gap-6">
    <header>
      <p className="text-[13px] text-fg-muted">Service stations</p>
      <h1 className={pageTitle}>Preparation board</h1>
      <p className={pageLead}>Food and drinks have their own tickets. Each station can finish its part independently.</p>
    </header>
    <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <Tabs label="Preparation station" variant="pill" items={stationItems} value={station} onValueChange={(value) => setStation(value as Station)} />
      <Button variant="secondary" leadingIcon={<RefreshCw />} onClick={() => void refresh().catch((caught) => setError(caught instanceof Error ? caught.message : 'Could not refresh.'))}>Refresh orders</Button>
    </div>
    {error && <AlertBanner variant="danger" title="Could not update orders">{error}</AlertBanner>}
    <p className="text-[13px] leading-5 text-fg-muted"><strong className="font-medium text-fg">{activeCount} {activeCount === 1 ? 'ticket' : 'tickets'} to prepare</strong> · Oldest first, left to right · Updates every 10 seconds</p>
    <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-4 lg:grid-cols-3">
      {lanes.map((lane) => {
        const laneTickets = tickets.filter((ticket) => ticket.status === lane.status)
        return <section className="rounded-[24px] bg-[color-mix(in_srgb,var(--fg)_4%,transparent)] p-3" key={lane.status} aria-label={lane.title}>
          <div className="flex items-start gap-2.5 px-2 pb-3 pt-1.5">
            <span className="mt-0.5"><StatusIcon status={lane.icon} label={null} /></span>
            <div className="min-w-0 flex-1"><h2 className="text-sm font-semibold">{lane.title}</h2><p className="text-xs leading-4 text-fg-muted">{lane.hint}</p></div>
            <Badge size="md">{laneTickets.length}</Badge>
          </div>
          {laneTickets.length ? <div className="grid gap-3">
            {laneTickets.map((ticket, index) => {
              const overdue = now - new Date(ticket.order.created_at).getTime() >= 15 * 60000 && ticket.status !== 'ready'
              const first = index === 0 && lane.status !== 'ready'
              return <article className={`${card} grid gap-3 p-4 ${first ? 'shadow-[0_0_0_2px_var(--select),0_4px_12px_rgb(0_0_0/0.06)]' : ''}`} key={ticket.order.id}>
                {lane.status !== 'ready' && <div><Badge tone={first ? 'accent' : 'neutral'} variant={first ? 'solid' : 'soft'}>{index === 0 ? '1 · Do this first' : `${index + 1} · Next in line`}</Badge></div>}
                <header className="flex items-start justify-between gap-3">
                  <div className="min-w-0"><span className="text-xs text-fg-muted">Order #{ticket.order.id}</span><h3 className="text-base font-semibold leading-6 tracking-[-0.01em]">{orderDestination(ticket.order)}</h3></div>
                  <Badge tone={overdue ? 'danger' : 'neutral'} icon={<Clock />}>{waitLabel(ticket.order.created_at, now)}</Badge>
                </header>
                <p className="-mt-2 text-xs text-fg-muted">{new Date(ticket.order.created_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}{ticket.order.source === 'customer_qr' ? ' · Customer QR' : ' · Staff order'}</p>
                {lane.status === 'placed'
                  ? <OrderItemList items={ticket.items} />
                  : <KitchenChecklist items={ticket.items} busyItemId={busyItemId} onToggle={(item) => void toggleItem(ticket.order, item)} />}
                {ticket.order.note && <div className="grid gap-0.5 rounded-xl bg-warning-soft p-3 text-[13px] leading-5 text-warning-text"><strong className="font-medium">Order note</strong><span>{ticket.order.note}</span></div>}
                {lane.status === 'ready'
                  ? <p className="flex items-center gap-1.5 text-[13px] font-medium leading-5 text-success-text"><Check size={16} strokeWidth={1.75} aria-hidden="true" className="flex-none" />Ready for pickup or service</p>
                  : lane.status === 'placed'
                    ? <Button size="lg" className="w-full" loading={busyId === ticket.order.id} onClick={() => void advance(ticket)}>Start preparing</Button>
                    : <Button size="md" variant="secondary" className="w-full" loading={busyId === ticket.order.id} onClick={() => void advance(ticket)}>Mark all made</Button>}
              </article>
            })}
          </div> : <EmptyState size="sm" variant="first-use" title={lane.status === 'ready' ? 'Nothing ready yet' : 'No tickets here right now'} />}
        </section>
      })}
    </div>
  </div>
}
