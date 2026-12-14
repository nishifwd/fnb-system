import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { CalendarPlus, X } from 'lucide-react'
import { api, type LeaveBalance, type MyLeave as MyLeaveData } from '../api'
import { daysBetween, rangeLabel, toDateInput } from '../dateInput'
import { Sheet } from './Sheet'
import { dayCount, selectClass } from '../leave'
import { LeaveStatusBadge } from './leaveBits'
import { AlertBanner } from './uistacks/alert-banner'
import { Button } from './uistacks/button'
import { EmptyState } from './uistacks/empty-state'
import { Input } from './uistacks/input'
import { Skeleton } from './uistacks/skeleton'
import { Textarea } from './uistacks/textarea'
import { card, pageLead, pageTitle } from './ui'

type Form = { type: string, start: string, end: string, days: string, reason: string }
const emptyForm = (type = ''): Form => ({ type, start: toDateInput(new Date()), end: toDateInput(new Date()), days: '1', reason: '' })

/** The signed-in person's leave: what is left this year, and a simple request form that works on a phone. */
export function MyLeave() {
  const [data, setData] = useState<MyLeaveData | null>(null)
  const [open, setOpen] = useState(false)
  const [form, setForm] = useState<Form>(emptyForm)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [formError, setFormError] = useState('')
  const [message, setMessage] = useState('')
  const [today] = useState(() => toDateInput(new Date()))

  const load = useCallback(() => api.myLeave()
    .then((next) => { setData(next); setError('') })
    .catch((caught: unknown) => setError(caught instanceof Error ? caught.message : 'Could not load your leave.')), [])

  useEffect(() => { void load() }, [load])

  function openForm() {
    setForm(emptyForm(data?.balances[0] ? String(data.balances[0].type.id) : ''))
    setFormError('')
    setOpen(true)
  }

  /** Changing the dates suggests the number of days; the person can lower it for days they would not work. */
  function setDates(start: string, end: string) {
    const span = start && end && end >= start ? daysBetween(start, end) : 1
    setForm((current) => ({ ...current, start, end, days: String(span) }))
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setFormError('')
    try {
      await api.requestLeave({ leave_type_id: Number(form.type), start_date: form.start, end_date: form.end, days: Number(form.days), reason: form.reason.trim() || null })
      setOpen(false)
      setMessage('Request sent. You will see the answer here.')
      await load()
    } catch (caught) {
      setFormError(caught instanceof Error ? caught.message : 'Could not send the request.')
    } finally { setBusy(false) }
  }

  async function cancel(id: number) {
    setBusy(true)
    setError('')
    try {
      await api.cancelLeave(id)
      setMessage('Request cancelled.')
      await load()
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not cancel the request.')
    } finally { setBusy(false) }
  }

  const chosen: LeaveBalance | undefined = data?.balances.find((balance) => String(balance.type.id) === form.type)

  return <div className="grid grid-cols-[minmax(0,1fr)] gap-6">
    <header className="flex flex-wrap items-end justify-between gap-4">
      <div>
        <p className="text-[13px] text-fg-muted">Your time off</p>
        <h1 className={pageTitle}>My leave</h1>
        <p className={pageLead}>See what is left this year and ask for time off.</p>
      </div>
      {data?.linked && <Button leadingIcon={<CalendarPlus />} onClick={openForm}>Request leave</Button>}
    </header>

    {error && <AlertBanner variant="danger" title="Something went wrong">{error}</AlertBanner>}
    {message && <AlertBanner key={message} variant="success" title={message} dismissible onOpenChange={(visible) => { if (!visible) setMessage('') }} />}
    {!data && !error && <div className="grid gap-3" role="status" aria-label="Loading your leave">{[0, 1, 2].map((index) => <Skeleton key={index} shape="block" height={72} radius={16} />)}</div>}

    {data && !data.linked && <div className={`${card} grid place-items-center p-6`}>
      <EmptyState size="sm" variant="first-use" title="Your login is not linked to an employee yet" description="Ask the owner to link it in HR, then you can request leave here." />
    </div>}

    {data?.linked && <>
      <section aria-label="Leave left this year" className="grid grid-cols-1 gap-3 sm:grid-cols-3">
        {data.balances.map((balance) => <div key={balance.type.id} className={`${card} grid gap-1 p-4`}>
          <p className="text-[13px] text-fg-muted">{balance.type.name}</p>
          <p className="text-[28px] font-semibold leading-9 tabular-nums tracking-[-0.02em]">{balance.remaining === null ? 'No limit' : dayCount(balance.remaining)}</p>
          <p className="text-xs leading-4 text-fg-muted">
            {balance.entitled === null ? `${balance.used} used` : `of ${balance.entitled} this year · ${balance.used} used`}{balance.pending > 0 ? ` · ${balance.pending} waiting` : ''}
          </p>
        </div>)}
      </section>

      <section className="grid gap-3" aria-labelledby="my-requests">
        <h2 id="my-requests" className="text-base font-semibold leading-6">Your requests</h2>
        {data.requests.length === 0
          ? <div className={`${card} grid place-items-center p-6`}><EmptyState size="sm" variant="first-use" title="No requests yet" description="Tap Request leave to ask for time off." /></div>
          : <ul className="grid gap-3">
            {data.requests.map((request) => <li key={request.id} className={`${card} grid gap-2 p-4`}>
              <div className="flex flex-wrap items-start justify-between gap-2">
                <div className="min-w-0">
                  <p className="text-sm font-semibold">{request.leave_type} · {dayCount(request.days)}</p>
                  <p className="text-[13px] text-fg-muted">{rangeLabel(request.start_date, request.end_date)} {request.end_date.slice(0, 4)}</p>
                </div>
                <LeaveStatusBadge status={request.status} />
              </div>
              {request.reason && <p className="text-[13px] leading-5 text-fg-muted">Your reason: {request.reason}</p>}
              {request.decision_note && <p className="rounded-xl bg-subtle px-3 py-2 text-[13px] leading-5">Manager: {request.decision_note}</p>}
              {request.status === 'pending' && <div><Button variant="ghost" size="md" leadingIcon={<X />} disabled={busy} onClick={() => void cancel(request.id)}>Cancel request</Button></div>}
            </li>)}
          </ul>}
      </section>
    </>}

    <Sheet
      open={open}
      title="Request leave"
      description="A manager will approve or reject it. You can cancel while it is waiting."
      onClose={() => { if (!busy) setOpen(false) }}
      footer={<>
        <Button type="button" variant="ghost" disabled={busy} onClick={() => setOpen(false)}>Cancel</Button>
        <Button type="submit" form="leave-form" loading={busy}>Send request</Button>
      </>}
    >
      {formError && <AlertBanner variant="danger" title="Could not send the request" className="mb-4">{formError}</AlertBanner>}
      <form id="leave-form" className="grid gap-5" onSubmit={(event) => void submit(event)}>
        <label className="grid gap-1.5 text-[13px] font-medium">
          Type of leave
          <select className={selectClass} value={form.type} onChange={(event) => setForm({ ...form, type: event.target.value })} required>
            {data?.balances.map((balance) => <option key={balance.type.id} value={balance.type.id}>{balance.type.name}</option>)}
          </select>
          {chosen && <span className="text-xs font-normal text-fg-muted">{chosen.remaining === null ? 'No yearly limit.' : `${dayCount(chosen.remaining)} left this year.`}</span>}
        </label>
        <div className="grid grid-cols-2 gap-3">
          <Input label="From" type="date" value={form.start} min={today} onValueChange={(start) => setDates(start, form.end < start ? start : form.end)} required />
          <Input label="To" type="date" value={form.end} min={form.start} onValueChange={(end) => setDates(form.start, end)} required />
        </div>
        <Input label="Days to count" type="number" inputMode="numeric" min={1} value={form.days} onValueChange={(days) => setForm({ ...form, days })} hint="Filled in from the dates. Lower it if some days are your days off." required />
        <Textarea label="Reason (optional)" value={form.reason} onValueChange={(reason) => setForm({ ...form, reason })} maxLength={300} minRows={2} placeholder="e.g. Family trip" />
      </form>
    </Sheet>
  </div>
}
