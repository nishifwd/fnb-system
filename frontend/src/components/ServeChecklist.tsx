import { Check, Undo2 } from 'lucide-react'
import type { OrderLine, OrderStatus } from '../api'
import { Badge } from './uistacks/badge'
import { Button } from './uistacks/button'
import { ItemDetails } from './OrderItemList'

type Props = {
  items: OrderLine[]
  takeaway: boolean
  busyItemId: number | null
  onServe: (item: OrderLine, served: boolean) => void
}

const waiting = { placed: 'Waiting', preparing: 'Preparing' } as const satisfies Partial<Record<OrderStatus, string>>

/** The lines of an open order for the waiter: serve each line as it comes out, or undo a mistaken tap. */
export function ServeChecklist({ items, takeaway, busyItemId, onServe }: Props) {
  const served = items.filter((item) => item.status === 'served').length
  const verb = takeaway ? 'collected' : 'served'

  return <div className="grid gap-2">
    {items.length > 1 && <p className="text-[13px] leading-5 text-fg-muted">
      <strong className="font-medium text-fg">{served} of {items.length}</strong> {verb}
    </p>}
    <ul className="grid gap-2">
      {items.map((item) => <li key={item.id} className={`flex items-start justify-between gap-3 rounded-xl px-3 py-2.5 ${item.status === 'served' ? 'bg-success-soft' : 'bg-subtle'}`}>
        <div className="min-w-0 flex-1">
          <strong className="block break-words text-sm font-semibold leading-6">{item.quantity} × {item.name}</strong>
          <ItemDetails item={item} />
        </div>
        <div className="flex flex-none items-center">
          {item.status === 'ready' && <Button size="md" leadingIcon={<Check />} disabled={busyItemId === item.id} aria-label={`Mark ${item.quantity} × ${item.name} ${verb}`} onClick={() => onServe(item, true)}>{takeaway ? 'Collected' : 'Serve'}</Button>}
          {item.status === 'served' && <div className="flex items-center gap-1">
            <Badge tone="success" size="sm" icon={<Check />}>{takeaway ? 'Collected' : 'Served'}</Badge>
            <Button size="md" variant="ghost" aria-label={`Undo ${verb} for ${item.quantity} × ${item.name}`} disabled={busyItemId === item.id} onClick={() => onServe(item, false)}><Undo2 /></Button>
          </div>}
          {(item.status === 'placed' || item.status === 'preparing') && <Badge tone={item.status === 'preparing' ? 'warning' : 'neutral'} size="sm">{waiting[item.status]}</Badge>}
        </div>
      </li>)}
    </ul>
  </div>
}
