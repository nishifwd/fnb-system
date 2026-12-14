import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { Check, Pencil, Plus, X } from 'lucide-react'
import { api, type LeaveInbox, type LeaveRequest, type LeaveType } from '../api'
import { rangeLabel } from '../dateInput'
import { Sheet } from './Sheet'
import { dayCount } from '../leave'
import { LeaveStatusBadge } from './leaveBits'
import { AlertBanner } from './uistacks/alert-banner'
import { Badge } from './uistacks/badge'
import { Button } from './uistacks/button'
import { EmptyState } from './uistacks/empty-state'
import { Input } from './uistacks/input'
import { Skeleton } from './uistacks/skeleton'
import { Switch } from './uistacks/switch'
import { Textarea } from './uistacks/textarea'
import { card } from './ui'

type TypeForm = { id?: number, name: string, days: string, paid: boolean, active: boolean }

/** HR, Leave: the manager's inbox of requests, and (owner only) the leave types and yearly allowances. */
export function HrLeave({ canManage }: { canManage: boolean }) {
  const [inbox, setInbox] = useState<LeaveInbox | null>(null)
  const [types, setTypes] = useState<LeaveType[] | null>(null)
  const [rejecting, setRejecting] = useState<LeaveRequest | null>(null)
  const [note, setNote] = useState('')
  const [typeForm, setTypeForm] = useState<TypeForm | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [formError, setFormError] = useState('')
  const [message, setMessage] = useState('')

  const load = useCallback(() => Promise.all([api.leaveInbox(), api.leaveTypes()])
    .then(([nextInbox, nextTypes]) => { setInbox(nextInbox); setTypes(nextTypes); setError('') })
    .catch((caught: unknown) => setError(caught instanceof Error ? caught.message : 'Could not load leave.')), [])

  useEffect(() => { void load() }, [load])

  async function decide(request: LeaveRequest, decision: 'approved' | 'rejected', reason: string | null) {
    setBusy(true)
    setError('')
    setFormError('')
    try {
      await api.decideLeave(request.id, decision, reason)
      setRejecting(null)
      setMessage(`${request.employee_name}'s leave was ${decision}.`)
      await load()
    } catch (caught) {
      const text = caught instanceof Error ? caught.message : 'Could not save the decision.'
      if (rejecting) setFormError(text); else setError(text)
    } finally { setBusy(false) }
  }

  async function saveType(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!typeForm) return
    setBusy(true)
    setFormError('')
    try {
      await api.saveLeaveType({ name: typeForm.name, days_per_year: typeForm.days.trim() === '' ? null : Number(typeForm.days), is_paid: typeForm.paid, is_active: typeForm.active }, typeForm.id)
      setTypeForm(null)
      await load()
    } catch (caught) {
      setFormError(caught instanceof Error ? caught.message : 'Could not save the leave type.')
    } finally { setBusy(false) }
  }

  const row = (request: LeaveRequest, actions: boolean) => <li key={request.id} className={`${card} grid gap-2 p-4`}>
    <div className="flex flex-wrap items-start justify-between gap-2">
      <div className="min-w-0">
        <p className="text-sm font-semibold">{request.employee_name}</p>
        <p className="text-[13px] text-fg-muted">{request.leave_type} · {dayCount(request.days)} · {rangeLabel(request.start_date, request.end_date)} {request.end_date.slice(0, 4)}</p>
      </div>
      <LeaveStatusBadge status={request.status} />
    </div>
    {request.reason && <p className="text-[13px] leading-5 text-fg-muted">Reason: {request.reason}</p>}
    {request.decision_note && <p className="rounded-xl bg-subtle px-3 py-2 text-[13px] leading-5">Note: {request.decision_note}</p>}
    {actions && <div className="flex flex-wrap gap-2">
      <Button size="md" leadingIcon={<Check />} disabled={busy} onClick={() => void decide(request, 'approved', null)}>Approve</Button>
      <Button size="md" variant="secondary" leadingIcon={<X />} disabled={busy} onClick={() => { setNote(''); setFormError(''); setRejecting(request) }}>Reject</Button>
    </div>}
  </li>

  return <div className="grid gap-6">
    {error && <AlertBanner variant="danger" title="Something went wrong">{error}</AlertBanner>}
    {message && <AlertBanner key={message} variant="success" title={message} dismissible onOpenChange={(open) => { if (!open) setMessage('') }} />}
    {!inbox && !error && <div className="grid gap-3" role="status" aria-label="Loading leave">{[0, 1, 2].map((index) => <Skeleton key={index} shape="block" height={72} radius={16} />)}</div>}

    {inbox && <>
      <section className="grid gap-3" aria-labelledby="leave-waiting">
        <h2 id="leave-waiting" className="flex items-center gap-2 text-base font-semibold leading-6">Waiting for a decision {inbox.pending.length > 0 && <Badge tone="warning" size="sm">{inbox.pending.length}</Badge>}</h2>
        {inbox.pending.length === 0
          ? <div className={`${card} grid place-items-center p-6`}><EmptyState size="sm" variant="first-use" title="Nothing waiting" description="Requests from staff show up here." /></div>
          : <ul className="grid gap-3 md:grid-cols-2">{inbox.pending.map((request) => row(request, true))}</ul>}
      </section>

      {inbox.decided.length > 0 && <section className="grid gap-3" aria-labelledby="leave-decided">
        <h2 id="leave-decided" className="text-base font-semibold leading-6">Recently decided</h2>
        <ul className="grid gap-3 md:grid-cols-2">{inbox.decided.map((request) => row(request, false))}</ul>
      </section>}
    </>}

    {types && <section className={`${card} overflow-hidden`} aria-labelledby="leave-types">
      <div className="flex items-center justify-between gap-3 border-b border-border px-4 py-3 sm:px-5">
        <div>
          <h2 id="leave-types" className="text-sm font-semibold">Leave types</h2>
          <p className="text-[13px] text-fg-muted">The yearly allowance each person gets.{canManage ? '' : ' Only the owner can change these.'}</p>
        </div>
        {canManage && <Button variant="secondary" leadingIcon={<Plus />} onClick={() => { setFormError(''); setTypeForm({ name: '', days: '', paid: true, active: true }) }}>Add type</Button>}
      </div>
      <ul className="divide-y divide-border">
        {types.map((leaveType) => <li key={leaveType.id} className="flex items-center gap-3 px-4 py-3 sm:px-5">
          <div className="min-w-0 flex-1">
            <p className="truncate text-sm font-medium">{leaveType.name}</p>
            <p className="text-[13px] text-fg-muted">{leaveType.days_per_year === null ? 'No yearly limit' : `${leaveType.days_per_year} days a year`} · {leaveType.is_paid ? 'Paid' : 'Unpaid'}</p>
          </div>
          {!leaveType.is_active && <Badge size="sm">Off</Badge>}
          {canManage && <Button variant="ghost" size="md" leadingIcon={<Pencil />} aria-label={`Edit ${leaveType.name}`} onClick={() => { setFormError(''); setTypeForm({ id: leaveType.id, name: leaveType.name, days: leaveType.days_per_year === null ? '' : String(leaveType.days_per_year), paid: leaveType.is_paid, active: leaveType.is_active }) }}>Edit</Button>}
        </li>)}
      </ul>
      <p className="border-t border-border px-4 py-3 text-xs leading-5 text-fg-muted sm:px-5">Starting values are only a suggestion. Set them to match your staff contracts and the current Employment Act.</p>
    </section>}

    <Sheet
      open={rejecting !== null}
      title={rejecting ? `Reject ${rejecting.employee_name}'s leave` : ''}
      description="The note is shown to them. It is optional but kind."
      onClose={() => { if (!busy) setRejecting(null) }}
      footer={<>
        <Button type="button" variant="ghost" disabled={busy} onClick={() => setRejecting(null)}>Back</Button>
        <Button type="button" loading={busy} onClick={() => rejecting && void decide(rejecting, 'rejected', note.trim() || null)}>Reject request</Button>
      </>}
    >
      {formError && <AlertBanner variant="danger" title="Could not save" className="mb-4">{formError}</AlertBanner>}
      <Textarea label="Note (optional)" value={note} onValueChange={setNote} maxLength={300} minRows={3} placeholder="e.g. We are short staffed that week" />
    </Sheet>

    <Sheet
      open={typeForm !== null}
      title={typeForm?.id ? 'Edit leave type' : 'New leave type'}
      description="Leave the days empty for no yearly limit."
      onClose={() => { if (!busy) setTypeForm(null) }}
      footer={<>
        <Button type="button" variant="ghost" disabled={busy} onClick={() => setTypeForm(null)}>Cancel</Button>
        <Button type="submit" form="leave-type-form" loading={busy}>Save</Button>
      </>}
    >
      {formError && <AlertBanner variant="danger" title="Could not save" className="mb-4">{formError}</AlertBanner>}
      {typeForm && <form id="leave-type-form" className="grid gap-5" onSubmit={(event) => void saveType(event)}>
        <Input label="Name" value={typeForm.name} onValueChange={(name) => setTypeForm({ ...typeForm, name })} required maxLength={80} placeholder="e.g. Annual leave" />
        <Input label="Days per year" type="number" inputMode="numeric" min={0} max={366} value={typeForm.days} onValueChange={(days) => setTypeForm({ ...typeForm, days })} hint="Empty means no limit." />
        <Switch label="Paid leave" checked={typeForm.paid} onCheckedChange={(paid) => setTypeForm({ ...typeForm, paid })} />
        <Switch label="Staff can request it" checked={typeForm.active} onCheckedChange={(active) => setTypeForm({ ...typeForm, active })} />
      </form>}
    </Sheet>
  </div>
}
