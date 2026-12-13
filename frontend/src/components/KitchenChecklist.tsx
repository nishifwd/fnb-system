import { Check } from 'lucide-react'
import type { OrderLine } from '../api'
import { ItemDetails } from './OrderItemList'

type Props = {
  items: OrderLine[]
  busyItemId: number | null
  onToggle: (item: OrderLine) => void
}

/** The lines of a started ticket. Tap a line to tick it off as made; tap it again to undo. */
export function KitchenChecklist({ items, busyItemId, onToggle }: Props) {
  const made = items.filter((item) => item.status === 'ready' || item.status === 'served').length
  const percent = items.length ? Math.round((made / items.length) * 100) : 0

  return <div className="grid gap-2">
    <div className="grid gap-1.5">
      <div className="flex items-baseline justify-between text-[13px]">
        <span className="font-medium">{made === items.length ? 'All made' : `${made} of ${items.length} made`}</span>
        <span className="text-xs text-fg-muted">{made === items.length ? 'Tap an item to undo' : 'Tap an item to tick it off'}</span>
      </div>
      <div className="h-1.5 overflow-hidden rounded-full bg-muted" role="progressbar" aria-label="Items made" aria-valuemin={0} aria-valuemax={items.length} aria-valuenow={made}>
        <div className="h-full rounded-full bg-success transition-[width] duration-300 motion-reduce:transition-none" style={{ width: `${percent}%` }} />
      </div>
    </div>
    <ul className="grid gap-2">
      {items.map((item) => {
        const done = item.status === 'ready' || item.status === 'served'
        const served = item.status === 'served'
        return <li key={item.id}>
          <button
            type="button"
            role="checkbox"
            aria-checked={done}
            disabled={served || busyItemId === item.id}
            onClick={() => onToggle(item)}
            className={`flex min-h-14 w-full items-start gap-3 rounded-xl px-3 py-2.5 text-left outline-none transition-colors focus-visible:ring-2 focus-visible:ring-[var(--select)] focus-visible:ring-offset-2 disabled:opacity-60 ${done ? 'bg-success-soft' : 'bg-subtle hover:bg-muted'}`}
          >
            <span className={`mt-0.5 grid size-7 flex-none place-items-center rounded-full transition-colors ${done ? 'bg-success text-white' : 'bg-surface text-transparent shadow-[inset_0_0_0_2px_var(--fg-subtle)]'}`} aria-hidden="true">
              <Check size={16} strokeWidth={3} />
            </span>
            <span className="min-w-0 flex-1">
              <strong className="block text-sm font-semibold leading-6">{item.quantity} × {item.name}</strong>
              <ItemDetails item={item} />
            </span>
            {done && <span className="mt-1 flex-none text-xs font-medium text-success-text">{served ? 'Served' : 'Made'}</span>}
          </button>
        </li>
      })}
    </ul>
  </div>
}
