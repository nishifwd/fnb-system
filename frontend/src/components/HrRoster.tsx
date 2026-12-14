import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { ChevronLeft, ChevronRight, Copy, Megaphone, Plus, Trash2 } from 'lucide-react'
import { api, type RosterWeek, type Shift } from '../api'
import { shiftDay, toDateInput } from '../dateInput'
import { Sheet } from './Sheet'
import { AlertBanner } from './uistacks/alert-banner'
import { Badge } from './uistacks/badge'
import { Button } from './uistacks/button'
import { EmptyState } from './uistacks/empty-state'
import { IconButton } from './uistacks/icon-button'
import { Input } from './uistacks/input'
import { Skeleton } from './uistacks/skeleton'
import { card } from './ui'

/** The Monday of the week holding a YYYY-MM-DD day. */
function mondayOf(day: string) {
  const weekday = new Date(`${day}T12:00:00`).getDay()
  return shiftDay(day, -((weekday + 6) % 7))
}
const weekday = (day: string) => new Date(`${day}T12:00:00`).toLocaleDateString([], { weekday: 'short' })
const dayMonth = (day: string) => new Date(`${day}T12:00:00`).toLocaleDateString([], { day: 'numeric', month: 'short' })
const minutes = (clock: string) => Number(clock.slice(0, 2)) * 60 + Number(clock.slice(3, 5))
const length = (shift: Shift) => minutes(shift.end_time) - minutes(shift.start_time)
const hours = (total: number) => `${Number.isInteger(total / 60) ? total / 60 : (total / 60).toFixed(1)}h`

type Draft = { id?: number, employeeId: number, employeeName: string, date: string, start: string, end: string, note: string }

/** The weekly roster: one row per employee, one column per day. New shifts are drafts until the week is published. */
export function HrRoster() {
  const [week, setWeek] = useState(() => mondayOf(toDateInput(new Date())))
  const [data, setData] = useState<RosterWeek | null>(null)
  const [draft, setDraft] = useState<Draft | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [formError, setFormError] = useState('')
  const [message, setMessage] = useState('')
  const [todayKey] = useState(() => toDateInput(new Date()))

  const load = useCallback((target: string) => api.roster(target)
    .then((next) => { setData(next); setError('') })
    .catch((caught: unknown) => setError(caught instanceof Error ? caught.message : 'Could not load the roster.')), [])

  useEffect(() => { void load(week) }, [load, week])

  function go(target: string) {
    setData(null)
    setMessage('')
    setWeek(target)
  }

  async function run(action: () => Promise<string>) {
    setBusy(true)
    setError('')
    try {
      setMessage(await action())
      await load(week)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Something went wrong.')
    } finally { setBusy(false) }
  }

  const publish = () => run(async () => {
    const { published } = await api.publishRoster(week)
    return `Published ${published} ${published === 1 ? 'shift' : 'shifts'}. Staff can see them under My shifts.`
  })

  const copyLastWeek = () => run(async () => {
    const { created, skipped } = await api.copyRoster(shiftDay(week, -7), week)
    if (created === 0 && skipped === 0) return 'Last week has no shifts to copy.'
    return `Copied ${created} ${created === 1 ? 'shift' : 'shifts'} as drafts${skipped ? ` (${skipped} skipped: left the team or already planned)` : ''}.`
  })

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!draft) return
    setBusy(true)
    setFormError('')
    try {
      await api.saveShift({ employee_id: draft.employeeId, work_date: draft.date, start_time: draft.start, end_time: draft.end, note: draft.note.trim() || null }, draft.id)
      setDraft(null)
      await load(week)
    } catch (caught) {
      setFormError(caught instanceof Error ? caught.message : 'Could not save the shift.')
    } finally { setBusy(false) }
  }

  async function remove() {
    if (!draft?.id) return
    setBusy(true)
    setFormError('')
    try {
      await api.deleteShift(draft.id)
      setDraft(null)
      await load(week)
    } catch (caught) {
      setFormError(caught instanceof Error ? caught.message : 'Could not remove the shift.')
    } finally { setBusy(false) }
  }

  function add(employeeId: number, employeeName: string, date: string) {
    setFormError('')
    setDraft({ employeeId, employeeName, date, start: '09:00', end: '17:00', note: '' })
  }

  function edit(shift: Shift, employeeName: string) {
    setFormError('')
    setDraft({ id: shift.id, employeeId: shift.employee_id, employeeName, date: shift.work_date, start: shift.start_time, end: shift.end_time, note: shift.note ?? '' })
  }

  const thisWeek = mondayOf(todayKey)
  const range = data ? `${dayMonth(data.dates[0])} – ${dayMonth(data.dates[6])} ${new Date(`${data.dates[6]}T12:00:00`).getFullYear()}` : ''
  const grid = 'grid-cols-[9rem_repeat(7,minmax(6.25rem,1fr))_3.75rem]'

  return <div className="grid gap-4">
    <div className="flex flex-wrap items-center justify-between gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <IconButton aria-label="Previous week" variant="outline" onClick={() => go(shiftDay(week, -7))}><ChevronLeft /></IconButton>
        <div className="min-w-[10.5rem] text-center">
          <p className="text-sm font-semibold" aria-live="polite">{range || 'Loading…'}</p>
          {week !== thisWeek && <button type="button" className="text-xs text-select-text underline-offset-2 hover:underline" onClick={() => go(thisWeek)}>Back to this week</button>}
        </div>
        <IconButton aria-label="Next week" variant="outline" onClick={() => go(shiftDay(week, 7))}><ChevronRight /></IconButton>
      </div>
      <div className="flex flex-wrap gap-2">
        <Button variant="secondary" leadingIcon={<Copy />} disabled={busy || !data} onClick={() => void copyLastWeek()}>Copy last week</Button>
        <Button leadingIcon={<Megaphone />} disabled={busy || !data || data.drafts === 0} onClick={() => void publish()}>
          {data && data.drafts > 0 ? `Publish ${data.drafts} ${data.drafts === 1 ? 'draft' : 'drafts'}` : 'Nothing to publish'}
        </Button>
      </div>
    </div>

    {error && <AlertBanner variant="danger" title="Something went wrong">{error}</AlertBanner>}
    {message && <AlertBanner key={message} variant="success" title={message} dismissible onOpenChange={(open) => { if (!open) setMessage('') }} />}
    <p className="text-[13px] leading-5 text-fg-muted">Dashed shifts are drafts only managers can see. Publish the week to show them to staff. Changing a published shift takes effect straight away.</p>

    {!data && !error && <div className="grid gap-2" role="status" aria-label="Loading roster">{[0, 1, 2, 3].map((index) => <Skeleton key={index} shape="block" height={56} radius={14} />)}</div>}

    {data && data.employees.length === 0 && <div className={`${card} grid place-items-center p-6`}>
      <EmptyState size="sm" variant="first-use" title="No employees to roster yet" description="Add employees in the Employees tab, then plan their shifts here." />
    </div>}

    {data && data.employees.length > 0 && <div className={`${card} overflow-x-auto overscroll-x-contain`}>
      <div className="min-w-[56rem]" role="table" aria-label={`Roster for ${range}`}>
        <div className={`grid ${grid} border-b border-border bg-subtle text-xs font-medium text-fg-muted`} role="row">
          <div className="sticky left-0 z-[1] bg-subtle px-3 py-2.5" role="columnheader">Employee</div>
          {data.dates.map((date) => <div key={date} role="columnheader" className={`px-2 py-2.5 ${date === todayKey ? 'font-semibold text-select-text' : ''}`}>
            {weekday(date)} <span className="font-normal">{dayMonth(date)}</span>
          </div>)}
          <div className="px-2 py-2.5 text-right" role="columnheader">Week</div>
        </div>
        {data.employees.map((employee) => {
          const mine = data.shifts.filter((shift) => shift.employee_id === employee.id)
          const total = mine.reduce((sum, shift) => sum + length(shift), 0)
          return <div key={employee.id} className={`grid ${grid} border-b border-border last:border-b-0`} role="row">
            <div className="sticky left-0 z-[1] min-w-0 bg-surface px-3 py-2.5" role="rowheader">
              <p className="truncate text-sm font-medium">{employee.name}</p>
              {employee.position && <p className="truncate text-xs text-fg-muted">{employee.position}</p>}
            </div>
            {data.dates.map((date) => <div key={date} role="cell" className={`grid content-start gap-1 px-1.5 py-1.5 ${date === todayKey ? 'bg-select-soft/40' : ''}`}>
              {data.leave.filter((leave) => leave.employee_id === employee.id && leave.start_date <= date && leave.end_date >= date).map((leave) => <span
                key={`${leave.start_date}-${leave.leave_type}`}
                className="truncate rounded-[10px] bg-warning-soft px-2 py-1 text-xs font-medium leading-4 text-warning-text"
                title={`${employee.name} is on ${leave.leave_type.toLowerCase()}`}
              >{leave.leave_type}</span>)}
              {mine.filter((shift) => shift.work_date === date).map((shift) => <button
                key={shift.id}
                type="button"
                onClick={() => edit(shift, employee.name)}
                aria-label={`${employee.name}, ${weekday(date)} ${shift.start_time} to ${shift.end_time}${shift.published_at ? '' : ', draft'}. Edit`}
                className={`min-h-9 rounded-[10px] px-2 py-1 text-left text-xs leading-4 outline-none focus-visible:ring-2 focus-visible:ring-[var(--select)] ${shift.published_at ? 'bg-select-soft text-select-text' : 'border border-dashed border-[var(--select)] bg-surface text-fg'}`}
              >
                <strong className="block font-semibold tabular-nums">{shift.start_time}–{shift.end_time}</strong>
                {shift.note && <span className="block truncate text-fg-muted">{shift.note}</span>}
              </button>)}
              <button
                type="button"
                onClick={() => add(employee.id, employee.name, date)}
                aria-label={`Add shift for ${employee.name} on ${weekday(date)} ${dayMonth(date)}`}
                className="grid h-7 place-items-center rounded-[10px] text-fg-subtle outline-none hover:bg-subtle hover:text-fg focus-visible:ring-2 focus-visible:ring-[var(--select)] pointer-coarse:h-9"
              ><Plus size={14} aria-hidden="true" /></button>
            </div>)}
            <div className="px-2 py-2.5 text-right text-sm tabular-nums text-fg-muted" role="cell">{total ? hours(total) : '–'}</div>
          </div>
        })}
      </div>
    </div>}
    {data && data.employees.length > 0 && data.shifts.length === 0 && <p className="text-[13px] text-fg-muted">Nothing planned this week. Tap + in a day to add a shift, or copy last week.</p>}

    <Sheet
      open={draft !== null}
      title={draft?.id ? `Edit shift for ${draft.employeeName}` : `New shift for ${draft?.employeeName ?? ''}`}
      description={draft ? `${weekday(draft.date)} ${dayMonth(draft.date)}` : ''}
      onClose={() => { if (!busy) setDraft(null) }}
      footer={<>
        {draft?.id && <Button type="button" variant="ghost" className="mr-auto text-danger-text" leadingIcon={<Trash2 />} disabled={busy} onClick={() => void remove()}>Remove</Button>}
        <Button type="button" variant="ghost" disabled={busy} onClick={() => setDraft(null)}>Cancel</Button>
        <Button type="submit" form="shift-form" loading={busy}>{draft?.id ? 'Save shift' : 'Add shift'}</Button>
      </>}
    >
      {formError && <AlertBanner variant="danger" title="Could not save this shift" className="mb-4">{formError}</AlertBanner>}
      {draft && <form id="shift-form" className="grid gap-5" onSubmit={(event) => void save(event)}>
        <div className="grid grid-cols-2 gap-3">
          <Input label="Starts" type="time" value={draft.start} onValueChange={(start) => setDraft({ ...draft, start })} required />
          <Input label="Ends" type="time" value={draft.end} onValueChange={(end) => setDraft({ ...draft, end })} required />
        </div>
        <Input label="Day" type="date" value={draft.date} onValueChange={(date) => setDraft({ ...draft, date })} required />
        <Input label="Note (optional)" value={draft.note} onValueChange={(note) => setDraft({ ...draft, note })} maxLength={200} placeholder="e.g. Bar, opening, training" />
        {draft.id && <p className="text-[13px] text-fg-muted">{data?.shifts.find((shift) => shift.id === draft.id)?.published_at ? <Badge tone="success" size="sm">Published</Badge> : <Badge size="sm">Draft</Badge>}</p>}
      </form>}
    </Sheet>
  </div>
}
