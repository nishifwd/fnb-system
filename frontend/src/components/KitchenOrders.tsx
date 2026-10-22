import { useEffect, useState } from 'react'
import { Button } from '@heroui/react'
import { api, orderDestination, type OrderLine, type OrderStatus, type ServiceOrder } from '../api'
import { OrderItemList } from './OrderItemList'

type Station = 'food' | 'drinks'
type Ticket = { order: ServiceOrder, items: OrderLine[], status: OrderStatus }

const lanes = [
  { status: 'placed', title: 'To start', hint: 'Oldest order first.' },
  { status: 'preparing', title: 'In progress', hint: 'Finish the oldest order first.' },
  { status: 'ready', title: 'Ready', hint: 'Oldest ready order first for pickup or service.' },
] as const

function stationTickets(orders: ServiceOrder[], station: Station): Ticket[] {
  return orders.flatMap((order) => {
    const items = order.items.filter((item) => item.is_drink === (station === 'drinks'))
    if (!items.length) return []
    return [{ order, items, status: items[0].status }]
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

  return <div className="section-stack kitchen-page">
    <div className="section-heading kitchen-title">
      <div><p className="eyebrow">SERVICE STATIONS</p><h1>Preparation board</h1></div>
      <p>Food and drinks have their own tickets. Each station can finish its part independently.</p>
    </div>
    <div className="kitchen-toolbar">
      <div className="kitchen-tabs" role="tablist" aria-label="Preparation station">
        {(['food', 'drinks'] as const).map((option) => {
          const count = (option === 'food' ? foodTickets : drinkTickets).filter((ticket) => ticket.status !== 'ready').length
          return <button key={option} type="button" role="tab" aria-selected={station === option} className={station === option ? 'active' : ''} onClick={() => setStation(option)}>
            <span>{option === 'food' ? 'Kitchen · Food' : 'Bar · Drinks'}</span><strong>{count}</strong>
          </button>
        })}
      </div>
      <Button variant="secondary" onPress={() => void refresh().catch((caught) => setError(caught instanceof Error ? caught.message : 'Could not refresh.'))}>Refresh orders</Button>
    </div>
    {error && <div className="error-message" role="alert">{error}</div>}
    <div className="kitchen-summary"><strong>{activeCount} {activeCount === 1 ? 'ticket' : 'tickets'} to prepare</strong><span>Oldest first, left to right · Updates every 10 seconds</span></div>
    <div className="kitchen-lanes">
      {lanes.map((lane) => {
        const laneTickets = tickets.filter((ticket) => ticket.status === lane.status)
        return <section className={`kitchen-lane kitchen-lane-${lane.status}`} key={lane.status} aria-label={lane.title}>
          <div className="kitchen-lane-heading"><div><h2>{lane.title} <span>{laneTickets.length}</span></h2><p>{lane.hint}</p></div></div>
          {laneTickets.length ? <div className="kitchen-ticket-grid">
            {laneTickets.map((ticket, index) => <article className={`kitchen-ticket${index === 0 && lane.status !== 'ready' ? ' kitchen-ticket-priority' : ''}`} key={ticket.order.id}>
              {lane.status !== 'ready' && <div className="kitchen-ticket-rank">{index === 0 ? '1 · Do this first' : `${index + 1} · Next in line`}</div>}
              <header className="kitchen-ticket-head">
                <div><span className="kitchen-ticket-number">Order #{ticket.order.id}</span><h3>{orderDestination(ticket.order)}</h3></div>
                <span className={`kitchen-ticket-age${now - new Date(ticket.order.created_at).getTime() >= 15 * 60000 && ticket.status !== 'ready' ? ' overdue' : ''}`}>{waitLabel(ticket.order.created_at, now)}</span>
              </header>
              <div className="kitchen-ticket-meta">{new Date(ticket.order.created_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}{ticket.order.source === 'customer_qr' ? ' · Customer QR' : ' · Staff order'}</div>
              <OrderItemList items={ticket.items} />
              {ticket.order.note && <div className="kitchen-ticket-note"><strong>Order note</strong><span>{ticket.order.note}</span></div>}
              {lane.status === 'ready'
                ? <div className="kitchen-ticket-done">Ready for pickup or service</div>
                : <Button className="kitchen-ticket-action" isDisabled={busyId === ticket.order.id} onPress={() => void advance(ticket)}>{lane.status === 'placed' ? 'Start preparing' : 'Mark ready'}</Button>}
            </article>)}
          </div> : <div className="kitchen-lane-empty">{lane.status === 'ready' ? 'Nothing ready yet.' : 'No tickets here right now.'}</div>}
        </section>
      })}
    </div>
  </div>
}
