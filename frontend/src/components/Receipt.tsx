import { Check, Clock } from 'lucide-react'
import { methodNames, type ReceiptData } from '../receiptData'

function Row({ label, value, tone }: { label: string, value: string, tone?: 'good' }) {
  return <div className="flex items-baseline justify-between gap-4 text-[13px]">
    <dt className="text-fg-muted">{label}</dt>
    <dd className={`m-0 text-right tabular-nums ${tone === 'good' ? 'text-success' : ''}`}>{value}</dd>
  </div>
}

/** One on-screen receipt for both a single order and a whole table. Digital first: it reads well on a phone, and "Save as PDF" prints the same card. */
export function Receipt({ data }: { data: ReceiptData }) {
  const paid = data.paidAt !== null
  const when = data.paidAt ? new Date(data.paidAt).toLocaleString(undefined, { day: 'numeric', month: 'short', year: 'numeric', hour: 'numeric', minute: '2-digit' }) : null
  const amount = `${data.currency} ${data.total}`
  const lineCount = data.groups.reduce((total, group) => total + group.items.reduce((sum, item) => sum + item.quantity, 0), 0)

  return <article className="mx-auto w-full max-w-[440px] overflow-hidden rounded-[28px] border border-border bg-surface text-fg shadow-card" aria-label={`Receipt ${data.number}`}>
    <header className="flex flex-col items-center gap-1 px-4 min-[360px]:px-6 pb-6 pt-8 text-center" style={{ background: 'linear-gradient(180deg, var(--select-soft), transparent)' }}>
      <span className={`grid size-12 place-items-center rounded-full ${paid ? 'bg-success text-white' : 'bg-subtle text-fg-muted'}`} aria-hidden="true">
        {paid ? <Check size={24} strokeWidth={2.4} /> : <Clock size={22} strokeWidth={2} />}
      </span>
      <div className="mt-3 text-sm font-medium text-fg-muted">{paid ? 'Payment received' : 'Amount due'}</div>
      <div className="text-[28px] min-[360px]:text-[36px] font-semibold leading-tight whitespace-nowrap tracking-[-0.02em] tabular-nums">{amount}</div>
      <div className="text-[13px] text-fg-muted">{paid ? `Paid to ${data.business.name}` : data.business.name}{when ? ` · ${when}` : ''}</div>
    </header>

    <dl className="grid gap-2 border-t border-dashed border-border px-4 min-[360px]:px-6 py-5">
      <Row label="Receipt" value={data.number} />
      <Row label="For" value={data.place} />
      {paid && data.method && <Row label="Paid by" value={methodNames[data.method]} />}
      {paid && data.reference && <Row label="Reference" value={data.reference} />}
      {!paid && <Row label="Status" value="Waiting for payment" />}
    </dl>

    <section className="border-t border-dashed border-border px-4 min-[360px]:px-6 py-5" aria-label="Items">
      <div className="mb-3 text-xs font-medium uppercase tracking-[0.08em] text-fg-muted">{lineCount} {lineCount === 1 ? 'item' : 'items'}</div>
      <div className="grid gap-4">
        {data.groups.map((group, index) => <div key={index} className="grid gap-3">
          {group.heading && <div className="text-[13px] font-semibold">{group.heading}</div>}
          <ul className="grid gap-3">
            {group.items.map((item) => <li key={item.id} className="flex items-start justify-between gap-4">
              <div className="min-w-0">
                <div className="text-sm font-medium leading-5"><span className="mr-1.5 tabular-nums text-fg-muted">{item.quantity}×</span>{item.name}</div>
                {item.notes.map((note) => <div key={note} className="mt-0.5 text-xs leading-4 text-fg-muted">{note}</div>)}
              </div>
              <span className="flex-none text-sm tabular-nums">{data.currency} {item.total}</span>
            </li>)}
          </ul>
        </div>)}
      </div>
    </section>

    <dl className="grid gap-2 border-t border-dashed border-border px-4 min-[360px]:px-6 pb-2 pt-5">
      <Row label="Subtotal" value={`${data.currency} ${data.subtotal}`} />
      {Number(data.discount) > 0 && <Row label="Discount" value={`− ${data.currency} ${data.discount}`} tone="good" />}
      {Number(data.serviceCharge.amount) > 0 && <Row label={`Service charge (${data.serviceCharge.rate}%)`} value={`${data.currency} ${data.serviceCharge.amount}`} />}
      {Number(data.tax.amount) > 0 && <Row label={`Tax (${data.tax.rate}%)`} value={`${data.currency} ${data.tax.amount}`} />}
    </dl>
    <div className="mx-4 min-[360px]:mx-6 mb-5 mt-3 flex items-baseline justify-between rounded-2xl bg-subtle px-4 py-3">
      <span className="text-sm font-medium">Total</span>
      <span className="text-lg font-semibold tabular-nums">{amount}</span>
    </div>

    <footer className="border-t border-border px-4 min-[360px]:px-6 py-5 text-center text-xs leading-5 text-fg-muted">
      <div className="font-medium text-fg">{paid ? 'Thank you for dining with us' : 'Thank you'}</div>
      {(data.business.address || data.business.phone) && <div className="mt-0.5">{[data.business.address, data.business.phone].filter(Boolean).join(' · ')}</div>}
    </footer>
  </article>
}
