import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { Camera, ChevronLeft, ChevronRight, MonitorSmartphone, Pencil, Plus, Trash2 } from 'lucide-react'
import { api, type AttendanceEntry, type AttendanceFlag, type Employee, type KioskDevice } from '../api'
import { shiftDay, toDateInput } from '../dateInput'
import { KIOSK_TOKEN_KEY } from '../kiosk'
import { Sheet } from './Sheet'
import { AlertBanner } from './uistacks/alert-banner'
import { Badge, type BadgeTone } from './uistacks/badge'
import { Button } from './uistacks/button'
import { EmptyState } from './uistacks/empty-state'
import { IconButton } from './uistacks/icon-button'
import { Input } from './uistacks/input'
import { Skeleton } from './uistacks/skeleton'
import { Textarea } from './uistacks/textarea'
import { card } from './ui'

const flagInfo: Record<AttendanceFlag, { label: string, tone: BadgeTone }> = {
  missing_clock_out: { label: 'No clock-out', tone: 'danger' },
  long_shift: { label: 'Over 12 hours', tone: 'warning' },
  very_short: { label: 'Under 5 minutes', tone: 'warning' },
  corrected: { label: 'Corrected', tone: 'neutral' },
  late: { label: 'Late', tone: 'warning' },
  left_early: { label: 'Left early', tone: 'warning' },
  off_roster: { label: 'Not on roster', tone: 'warning' },
}
const selectClass = 'h-9 w-full rounded-[12px] bg-surface px-3 text-sm text-fg shadow-[var(--shadow-control)] outline-none transition-shadow focus-visible:shadow-[0_0_0_2px_var(--select)]'

const today = () => toDateInput(new Date())
const toLocalInput = (iso: string | null) => iso ? `${toDateInput(new Date(iso))}T${new Date(iso).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' })}` : ''
const toIso = (local: string) => local ? new Date(local).toISOString() : null
const time = (iso: string) => new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
const dayLabel = (iso: string) => new Date(iso).toLocaleDateString([], { day: 'numeric', month: 'short' })
const hours = (minutes: number) => `${Math.floor(minutes / 60)}h ${String(minutes % 60).padStart(2, '0')}m`

type Form = { employee_id: string, clock_in: string, clock_out: string, reason: string }

export function HrAttendance({ canManage }: { canManage: boolean }) {
  const [date, setDate] = useState(today)
  const [entries, setEntries] = useState<AttendanceEntry[] | null>(null)
  const [employees, setEmployees] = useState<Employee[]>([])
  const [devices, setDevices] = useState<KioskDevice[]>([])
  const [editing, setEditing] = useState<AttendanceEntry | null>(null)
  const [form, setForm] = useState<Form>({ employee_id: '', clock_in: '', clock_out: '', reason: '' })
  const [open, setOpen] = useState(false)
  const [photo, setPhoto] = useState<{ entry: AttendanceEntry, side: 'in' | 'out' } | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const isTablet = Boolean(localStorage.getItem(KIOSK_TOKEN_KEY))

  const load = useCallback((day: string) => api.attendance(day)
    .then((result) => { setEntries(result.entries); setError('') })
    .catch((caught: unknown) => {
      setEntries([])
      setError(caught instanceof Error ? caught.message : 'Could not load attendance.')
    }), [])

  /** Changing the day clears the list first, so the old day is never shown under the new date. */
  function changeDate(next: string) {
    setEntries(null)
    setDate(next)
  }

  useEffect(() => { void load(date) }, [date, load])
  useEffect(() => {
    void api.employees().then(setEmployees).catch(() => {})
    if (canManage) void api.kioskDevices().then(setDevices).catch(() => {})
  }, [canManage])

  function openEntry(entry: AttendanceEntry | null) {
    setEditing(entry)
    setForm(entry
      ? { employee_id: String(entry.employee_id), clock_in: toLocalInput(entry.clock_in_at), clock_out: toLocalInput(entry.clock_out_at), reason: '' }
      : { employee_id: '', clock_in: `${date}T09:00`, clock_out: `${date}T17:00`, reason: '' })
    setError('')
    setMessage('')
    setOpen(true)
  }

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      await api.saveAttendance({
        employee_id: Number(form.employee_id), clock_in_at: toIso(form.clock_in)!, clock_out_at: toIso(form.clock_out), reason: form.reason.trim(),
      }, editing?.id)
      setOpen(false)
      setMessage(editing ? 'Entry corrected. The original times are kept.' : 'Entry added.')
      await load(date)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not save this entry.')
    } finally { setBusy(false) }
  }

  async function registerThisDevice() {
    if (isTablet && !window.confirm('This browser is already a clock-in tablet. Register it again with a new key?')) return
    setBusy(true)
    setError('')
    setMessage('')
    try {
      const { device, token } = await api.registerKioskDevice(`Tablet added ${new Date().toLocaleDateString()}`)
      localStorage.setItem(KIOSK_TOKEN_KEY, token)
      setDevices((current) => [...current, device])
      setMessage('This device is now a clock-in tablet. Open the clock-in screen to try it.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not register this device.')
    } finally { setBusy(false) }
  }

  async function revoke(device: KioskDevice) {
    if (!window.confirm(`Stop "${device.name}" from clocking people in? It will need to be set up again.`)) return
    setBusy(true)
    try {
      await api.revokeKioskDevice(device.id)
      setDevices(await api.kioskDevices())
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not remove this device.')
    } finally { setBusy(false) }
  }

  const activeDevices = devices.filter((device) => !device.revoked_at)
  const active = employees.filter((employee) => employee.is_active)

  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-6">
      {!open && error && <AlertBanner variant="danger" title="Something went wrong">{error}</AlertBanner>}
      {message && <AlertBanner key={message} variant="success" title={message} dismissible onOpenChange={(visible) => { if (!visible) setMessage('') }} />}

      <section className={`${card} overflow-hidden`} aria-label="Attendance">
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-border px-4 py-3 sm:px-5">
          <div className="flex items-center gap-1">
            <IconButton aria-label="Previous day" variant="ghost" onClick={() => changeDate(shiftDay(date, -1))}><ChevronLeft /></IconButton>
            <input type="date" aria-label="Day" value={date} max={today()} onChange={(event) => event.target.value && changeDate(event.target.value)} className="h-9 rounded-[12px] bg-surface px-3 text-sm shadow-[var(--shadow-control)] outline-none focus-visible:shadow-[0_0_0_2px_var(--select)]" />
            <IconButton aria-label="Next day" variant="ghost" disabled={date >= today()} onClick={() => changeDate(shiftDay(date, 1))}><ChevronRight /></IconButton>
            {date !== today() && <Button size="sm" variant="ghost" onClick={() => changeDate(today())}>Today</Button>}
          </div>
          <div className="flex flex-wrap gap-2">
            <Button size="sm" variant="secondary" leadingIcon={<MonitorSmartphone />} onClick={() => window.open('/kiosk', '_blank')}>Open clock-in screen</Button>
            <Button size="sm" leadingIcon={<Plus />} onClick={() => openEntry(null)}>Add missed shift</Button>
          </div>
        </div>
        {entries === null
          ? <div className="grid gap-3 p-5" role="status" aria-label="Loading attendance">{[0, 1, 2].map((index) => <Skeleton key={index} shape="block" height={56} radius={14} />)}</div>
          : entries.length === 0
            ? <EmptyState className="mx-auto px-4 py-10" size="sm" variant="first-use" title="No clock-ins this day" description="When staff clock in on the shop tablet they appear here, with a photo." />
            : <ul className="divide-y divide-border">
              {entries.map((entry) => (
                <li key={entry.id} className="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3 sm:px-5">
                  <div className="min-w-0 flex-1 basis-48">
                    <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm font-medium">
                      <span className="break-words">{entry.employee_name}</span>
                      {!entry.clock_out_at && !entry.flags.includes('missing_clock_out') && <Badge tone="success" dot>At work</Badge>}
                      {entry.flags.map((flag) => <Badge key={flag} tone={flagInfo[flag].tone}>{flagInfo[flag].label}</Badge>)}
                    </p>
                    <p className="mt-0.5 text-[13px] tabular-nums text-fg-muted">
                      {dayLabel(entry.clock_in_at)} {time(entry.clock_in_at)} – {entry.clock_out_at ? time(entry.clock_out_at) : 'still working'} · {hours(entry.minutes)}
                    </p>
                    {entry.corrected_at && (
                      <p className="mt-0.5 text-xs text-fg-muted">
                        Was {entry.original_clock_in_at ? time(entry.original_clock_in_at) : time(entry.clock_in_at)} – {entry.original_clock_out_at ? time(entry.original_clock_out_at) : '—'}. Reason: {entry.correction_reason}
                      </p>
                    )}
                  </div>
                  <div className="flex flex-none items-center">
                    {entry.has_in_photo && <Button size="sm" variant="ghost" leadingIcon={<Camera />} onClick={() => setPhoto({ entry, side: 'in' })}>In</Button>}
                    {entry.has_out_photo && <Button size="sm" variant="ghost" leadingIcon={<Camera />} onClick={() => setPhoto({ entry, side: 'out' })}>Out</Button>}
                    <IconButton aria-label={`Correct ${entry.employee_name}'s entry`} variant="ghost" onClick={() => openEntry(entry)}><Pencil /></IconButton>
                  </div>
                </li>
              ))}
            </ul>}
      </section>

      {canManage && (
        <section className={`${card} overflow-hidden`} aria-label="Clock-in tablets">
          <div className="flex flex-wrap items-center justify-between gap-3 border-b border-border px-4 py-3 sm:px-5">
            <h2 className="text-sm font-semibold">Clock-in tablet</h2>
            <Button size="sm" variant="secondary" leadingIcon={<MonitorSmartphone />} loading={busy} onClick={() => void registerThisDevice()}>Use this device as the clock-in tablet</Button>
          </div>
          <p className="px-4 pt-3 text-[13px] leading-5 text-fg-muted sm:px-5">Only a registered tablet can clock people in. Staff tap their name, enter their PIN and look at the camera. The tablet needs HTTPS for the camera, unless it opens the app on localhost.</p>
          {activeDevices.length === 0
            ? <p className="px-4 py-4 text-sm text-fg-muted sm:px-5">No tablet is registered yet.</p>
            : <ul className="mt-2 divide-y divide-border border-t border-border">
              {activeDevices.map((device) => (
                <li key={device.id} className="flex items-center gap-3 px-4 py-3 sm:px-5">
                  <div className="min-w-0 flex-1">
                    <p className="break-words text-sm font-medium">{device.name}</p>
                    <p className="text-[13px] text-fg-muted">{device.last_seen_at ? `Last used ${new Date(device.last_seen_at).toLocaleString()}` : 'Not used yet'}</p>
                  </div>
                  <IconButton aria-label={`Remove ${device.name}`} variant="ghost" className="text-danger-text" disabled={busy} onClick={() => void revoke(device)}><Trash2 /></IconButton>
                </li>
              ))}
            </ul>}
        </section>
      )}

      <Sheet
        open={open}
        title={editing ? `Correct ${editing.employee_name}'s entry` : 'Add missed shift'}
        description="Every change needs a reason. The first recorded times are kept so nothing disappears silently."
        onClose={() => { if (!busy) setOpen(false) }}
        footer={<>
          <Button type="button" variant="ghost" disabled={busy} onClick={() => setOpen(false)}>Cancel</Button>
          <Button type="submit" form="attendance-form" loading={busy}>{editing ? 'Save correction' : 'Add entry'}</Button>
        </>}
      >
        {error && <AlertBanner variant="danger" title="Could not save" className="mb-4">{error}</AlertBanner>}
        <form id="attendance-form" className="grid gap-5" onSubmit={(event) => void save(event)}>
          {!editing && (
            <label className="grid gap-1.5 text-[13px] font-medium">
              Employee
              <select className={selectClass} value={form.employee_id} onChange={(event) => setForm({ ...form, employee_id: event.target.value })} required>
                <option value="">Choose…</option>
                {active.map((employee) => <option key={employee.id} value={employee.id}>{employee.name}</option>)}
              </select>
            </label>
          )}
          <Input label="Clock in" type="datetime-local" value={form.clock_in} onValueChange={(clock_in) => setForm({ ...form, clock_in })} required />
          <Input label="Clock out" type="datetime-local" value={form.clock_out} onValueChange={(clock_out) => setForm({ ...form, clock_out })} hint="Leave empty if they are still working." />
          <Textarea label="Reason" value={form.reason} onValueChange={(reason) => setForm({ ...form, reason })} required maxLength={500} minRows={3} placeholder="Forgot to clock out, tablet was offline…" />
        </form>
      </Sheet>

      <Sheet open={photo !== null} title={photo ? `${photo.entry.employee_name} · clock ${photo.side}` : ''} description="Opening a photo is logged. It is deleted automatically after 90 days." onClose={() => setPhoto(null)} footer={<Button type="button" variant="ghost" onClick={() => setPhoto(null)}>Close</Button>}>
        {photo && <img src={`/api/v1/hr/attendance/${photo.entry.id}/photo/${photo.side}`} alt={`${photo.entry.employee_name} clocking ${photo.side}`} className="w-full rounded-2xl bg-subtle" />}
      </Sheet>
    </div>
  )
}
