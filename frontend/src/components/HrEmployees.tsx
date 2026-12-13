import { useEffect, useMemo, useState, type FormEvent } from 'react'
import { Pencil, Plus, Trash2, UserRoundPlus } from 'lucide-react'
import { api, type Employee, type EmployeeInput, type EmploymentType, type PayBasis, type StaffUser } from '../api'
import { Sheet } from './Sheet'
import { AlertBanner } from './uistacks/alert-banner'
import { Avatar } from './uistacks/avatar'
import { Badge } from './uistacks/badge'
import { Button } from './uistacks/button'
import { EmptyState } from './uistacks/empty-state'
import { FilterChips } from './uistacks/filter-chips'
import { IconButton } from './uistacks/icon-button'
import { Input } from './uistacks/input'
import { RadioGroup } from './uistacks/radio-group'
import { Skeleton } from './uistacks/skeleton'
import { Switch } from './uistacks/switch'
import { Textarea } from './uistacks/textarea'
import { card, pageLead, pageTitle } from './ui'

const employmentLabels: Record<EmploymentType, string> = { full_time: 'Full-time', part_time: 'Part-time', contract: 'Contract' }
const payLabels: Record<PayBasis, string> = { monthly: 'Monthly', hourly: 'Hourly' }
const selectClass = 'h-9 w-full rounded-[12px] bg-surface px-3 text-sm text-fg shadow-[var(--shadow-control)] outline-none transition-shadow focus-visible:shadow-[0_0_0_2px_var(--select)]'

type Form = {
  name: string, user_id: string, position: string, employment_type: EmploymentType, pay_basis: PayBasis, rate: string,
  phone: string, emergency_contact_name: string, emergency_contact_phone: string,
  pin: string, ic_number: string, bank_name: string, bank_account: string, start_date: string, end_date: string, notes: string, is_active: boolean,
}

const emptyForm = (): Form => ({
  name: '', user_id: '', position: '', employment_type: 'full_time', pay_basis: 'monthly', rate: '',
  phone: '', emergency_contact_name: '', emergency_contact_phone: '',
  pin: '', ic_number: '', bank_name: '', bank_account: '', start_date: '', end_date: '', notes: '', is_active: true,
})

const formFrom = (employee: Employee): Form => ({
  name: employee.name,
  user_id: employee.user_id ? String(employee.user_id) : '',
  position: employee.position ?? '',
  employment_type: employee.employment_type,
  pay_basis: employee.pay_basis,
  rate: employee.rate_cents ? (employee.rate_cents / 100).toFixed(2) : '',
  phone: employee.phone ?? '',
  emergency_contact_name: employee.emergency_contact_name ?? '',
  emergency_contact_phone: employee.emergency_contact_phone ?? '',
  pin: '',
  ic_number: employee.ic_number ?? '',
  bank_name: employee.bank_name ?? '',
  bank_account: employee.bank_account ?? '',
  start_date: employee.start_date ?? '',
  end_date: employee.end_date ?? '',
  notes: employee.notes ?? '',
  is_active: employee.is_active,
})

const blank = (value: string) => value.trim() === '' ? null : value.trim()

function toInput(form: Form): EmployeeInput {
  return {
    name: form.name.trim(),
    user_id: form.user_id ? Number(form.user_id) : null,
    position: blank(form.position),
    employment_type: form.employment_type,
    pay_basis: form.pay_basis,
    rate_cents: Math.round((Number(form.rate) || 0) * 100),
    phone: blank(form.phone),
    emergency_contact_name: blank(form.emergency_contact_name),
    emergency_contact_phone: blank(form.emergency_contact_phone),
    ic_number: blank(form.ic_number),
    bank_name: blank(form.bank_name),
    bank_account: blank(form.bank_account),
    start_date: blank(form.start_date),
    end_date: blank(form.end_date),
    notes: blank(form.notes),
    is_active: form.is_active,
  }
}

type Props = {
  /** Only the owner may read or change pay, IC number and bank details, and add or remove people. */
  canManage: boolean
  currency: string
}

export function HrEmployees({ canManage, currency }: Props) {
  const [employees, setEmployees] = useState<Employee[] | null>(null)
  const [logins, setLogins] = useState<StaffUser[]>([])
  const [filter, setFilter] = useState<string[]>(['active'])
  const [form, setForm] = useState<Form>(emptyForm)
  const [editing, setEditing] = useState<Employee | null>(null)
  const [viewing, setViewing] = useState<Employee | null>(null)
  const [open, setOpen] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')

  useEffect(() => {
    void api.employees().then(setEmployees).catch((caught) => {
      setEmployees([])
      setError(caught instanceof Error ? caught.message : 'Could not load employees.')
    })
    if (canManage) void api.staff().then(setLogins).catch(() => {})
  }, [canManage])

  const shown = useMemo(() => (employees ?? []).filter((employee) => {
    if (filter[0] === 'active') return employee.is_active
    if (filter[0] === 'inactive') return !employee.is_active
    return true
  }), [employees, filter])
  const activeCount = (employees ?? []).filter((employee) => employee.is_active).length
  const takenLogins = new Set((employees ?? []).filter((employee) => employee.user_id && employee.id !== editing?.id).map((employee) => employee.user_id))
  const unlinkedLogins = logins.filter((user) => !takenLogins.has(user.id))
  const withoutRecord = logins.filter((user) => !(employees ?? []).some((employee) => employee.user_id === user.id)).length

  function openNew() {
    setEditing(null)
    setForm(emptyForm())
    setError('')
    setMessage('')
    setOpen(true)
  }

  async function openEmployee(employee: Employee) {
    setError('')
    setMessage('')
    if (!canManage) { setViewing(employee); return }
    setBusy(true)
    try {
      const full = await api.employee(employee.id)
      setEditing(full)
      setForm(formFrom(full))
      setOpen(true)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not open this employee.')
    } finally { setBusy(false) }
  }

  function close() {
    if (busy) return
    setOpen(false)
    setViewing(null)
    setError('')
  }

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      const saved = await api.saveEmployee(toInput(form), editing?.id)
      if (form.pin) {
        await api.setEmployeePin(saved.id, form.pin)
        saved.has_pin = true
      }
      setEmployees((current) => editing ? (current ?? []).map((item) => item.id === saved.id ? saved : item) : [...(current ?? []), saved].sort((a, b) => a.name.localeCompare(b.name)))
      setMessage(editing ? 'Employee updated.' : 'Employee added.')
      setOpen(false)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not save this employee.')
    } finally { setBusy(false) }
  }

  async function remove(employee: Employee) {
    if (!window.confirm(`Delete ${employee.name}? This removes their HR record. To keep the history, mark them as no longer working here instead.`)) return
    setBusy(true)
    setError('')
    setMessage('')
    try {
      await api.deleteEmployee(employee.id)
      setEmployees((current) => (current ?? []).filter((item) => item.id !== employee.id))
      setMessage('Employee deleted.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not delete this employee.')
    } finally { setBusy(false) }
  }

  async function importStaff() {
    setBusy(true)
    setError('')
    setMessage('')
    try {
      const { created } = await api.importStaffAsEmployees()
      setEmployees(await api.employees())
      setMessage(created === 0 ? 'Everyone with a login already has an employee record.' : `Added ${created} ${created === 1 ? 'employee' : 'employees'} from your staff logins.`)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not import staff.')
    } finally { setBusy(false) }
  }

  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-6">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div className="min-w-0">
          <p className="text-[13px] text-fg-muted">Human resources</p>
          <h1 className={pageTitle}>Employees</h1>
          <p className={pageLead}>{canManage ? 'Everyone who works here, with or without a login. Pay, IC number and bank details are visible to the owner only.' : 'Everyone who works here. Pay and personal ID details are visible to the owner only.'}</p>
        </div>
        {canManage && (
          <div className="flex flex-wrap gap-2">
            {withoutRecord > 0 && <Button variant="secondary" leadingIcon={<UserRoundPlus />} disabled={busy} onClick={() => void importStaff()}>Import {withoutRecord} from Staff</Button>}
            <Button leadingIcon={<Plus />} onClick={openNew}>Add employee</Button>
          </div>
        )}
      </header>

      {!open && !viewing && error && <AlertBanner variant="danger" title="Something went wrong">{error}</AlertBanner>}
      {message && <AlertBanner key={message} variant="success" title={message} dismissible onOpenChange={(visible) => { if (!visible) setMessage('') }} />}

      <section className={`${card} overflow-hidden`} aria-label="Employees">
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-border px-4 py-3 sm:px-5">
          <h2 className="text-sm font-semibold">People <span className="ml-1 font-normal text-fg-muted">{shown.length}</span></h2>
          <FilterChips
            aria-label="Filter employees"
            size="sm"
            all="Everyone"
            clearLabel={false}
            multiple={false}
            value={filter}
            onValueChange={(value) => setFilter(value.length ? value : ['all'])}
            options={[{ value: 'active', label: 'Working here', count: activeCount }, { value: 'inactive', label: 'Left', count: (employees?.length ?? 0) - activeCount }]}
          />
        </div>
        {employees === null
          ? <div className="grid gap-3 p-5" role="status" aria-label="Loading employees">{[0, 1, 2].map((index) => <Skeleton key={index} shape="block" height={64} radius={14} />)}</div>
          : shown.length === 0
            ? <EmptyState className="mx-auto px-4 py-10" size="sm" variant="first-use" title={employees.length === 0 ? 'No employees yet' : 'No one matches this filter'} description={employees.length === 0 ? (canManage ? 'Add your team, or import everyone who already has a staff login.' : 'The owner has not added anyone yet.') : 'Try another filter.'} primaryAction={employees.length === 0 && canManage ? { label: 'Add employee', icon: <Plus />, onClick: openNew } : undefined} />
            : <ul className="divide-y divide-border">
              {shown.map((employee) => (
                <li key={employee.id} className="flex items-center gap-3 px-4 py-3 sm:px-5">
                  <Avatar name={employee.name} size="md" />
                  <button type="button" onClick={() => void openEmployee(employee)} className="min-w-0 flex-1 rounded-lg text-left outline-none focus-visible:ring-2 focus-visible:ring-[var(--select)]">
                    <span className="flex flex-wrap items-center gap-x-2 gap-y-1">
                      <span className="min-w-0 break-words text-sm font-medium">{employee.name}</span>
                      {!employee.is_active && <Badge tone="warning">Left</Badge>}
                      {employee.login_email ? <Badge tone="accent">Has login</Badge> : <Badge tone="neutral">No login</Badge>}
                      {!employee.has_pin && employee.is_active && <Badge tone="warning">No PIN</Badge>}
                    </span>
                    <span className="mt-0.5 block text-[13px] text-fg-muted">
                      {[employee.position, employmentLabels[employee.employment_type], payLabels[employee.pay_basis]].filter(Boolean).join(' · ')}
                    </span>
                  </button>
                  {canManage && (
                    <div className="flex flex-none items-center">
                      <IconButton aria-label={`Open ${employee.name}`} variant="ghost" disabled={busy} onClick={() => void openEmployee(employee)}><Pencil /></IconButton>
                      <IconButton aria-label={`Delete ${employee.name}`} variant="ghost" className="text-danger-text" disabled={busy} onClick={() => void remove(employee)}><Trash2 /></IconButton>
                    </div>
                  )}
                </li>
              ))}
            </ul>}
      </section>

      <Sheet
        open={open}
        title={editing ? editing.name : 'Add employee'}
        description="Pay, IC number and bank details are only shown to the owner, and every time they are opened or changed it is logged."
        onClose={close}
        footer={<>
          <Button type="button" variant="ghost" disabled={busy} onClick={close}>Cancel</Button>
          <Button type="submit" form="employee-form" loading={busy}>{editing ? 'Save employee' : 'Add employee'}</Button>
        </>}
      >
        {error && <AlertBanner variant="danger" title="Could not save this employee" className="mb-4">{error}</AlertBanner>}
        <form id="employee-form" className="grid gap-5" onSubmit={(event) => void save(event)}>
          <Input label="Full name" value={form.name} onValueChange={(name) => setForm({ ...form, name })} required maxLength={255} autoComplete="off" />
          <Input label="Position" value={form.position} onValueChange={(position) => setForm({ ...form, position })} maxLength={120} placeholder="Barista, Cook, Cashier…" autoComplete="off" />
          <label className="grid gap-1.5 text-[13px] font-medium">
            Staff login
            <select className={selectClass} value={form.user_id} onChange={(event) => setForm({ ...form, user_id: event.target.value })}>
              <option value="">No login (cannot sign in)</option>
              {unlinkedLogins.map((user) => <option key={user.id} value={user.id}>{user.name} · {user.email}</option>)}
            </select>
            <span className="text-xs font-normal text-fg-muted">Link the account this person signs in with. Not everyone needs one.</span>
          </label>
          <RadioGroup
            label="Employment"
            value={form.employment_type}
            onValueChange={(employment_type) => setForm({ ...form, employment_type: employment_type as EmploymentType })}
            options={(Object.keys(employmentLabels) as EmploymentType[]).map((value) => ({ value, label: employmentLabels[value] }))}
          />
          <RadioGroup
            label="Paid"
            value={form.pay_basis}
            onValueChange={(pay_basis) => setForm({ ...form, pay_basis: pay_basis as PayBasis })}
            options={[{ value: 'monthly', label: 'Monthly' }, { value: 'hourly', label: 'Hourly' }]}
          />
          <Input label={form.pay_basis === 'hourly' ? 'Hourly rate' : 'Monthly salary'} prefix={currency} inputMode="decimal" value={form.rate} onValueChange={(rate) => setForm({ ...form, rate: rate.replace(/[^0-9.]/g, '') })} placeholder="0.00" />
          <div className="grid gap-5 sm:grid-cols-2">
            <Input label="Start date" type="date" value={form.start_date} onValueChange={(start_date) => setForm({ ...form, start_date })} />
            <Input label="Last day" type="date" value={form.end_date} onValueChange={(end_date) => setForm({ ...form, end_date })} hint="Leave empty while they work here." />
          </div>
          <Input label="Phone" type="tel" value={form.phone} onValueChange={(phone) => setForm({ ...form, phone })} maxLength={40} autoComplete="off" />
          <div className="grid gap-5 sm:grid-cols-2">
            <Input label="Emergency contact" value={form.emergency_contact_name} onValueChange={(emergency_contact_name) => setForm({ ...form, emergency_contact_name })} maxLength={255} autoComplete="off" />
            <Input label="Emergency phone" type="tel" value={form.emergency_contact_phone} onValueChange={(emergency_contact_phone) => setForm({ ...form, emergency_contact_phone })} maxLength={40} autoComplete="off" />
          </div>
          <Input label="Clock-in PIN" inputMode="numeric" type="password" autoComplete="new-password" value={form.pin} onValueChange={(pin) => setForm({ ...form, pin: pin.replace(/\D/g, '').slice(0, 6) })} hint={editing?.has_pin ? 'A PIN is set. Type a new one to replace it, or leave empty to keep it.' : '4 to 6 digits. Staff use it with the shop tablet to clock in and out.'} />
          <Input label="IC or passport number" value={form.ic_number} onValueChange={(ic_number) => setForm({ ...form, ic_number })} maxLength={40} autoComplete="off" />
          <div className="grid gap-5 sm:grid-cols-2">
            <Input label="Bank" value={form.bank_name} onValueChange={(bank_name) => setForm({ ...form, bank_name })} maxLength={120} autoComplete="off" />
            <Input label="Account number" inputMode="numeric" value={form.bank_account} onValueChange={(bank_account) => setForm({ ...form, bank_account })} maxLength={60} autoComplete="off" />
          </div>
          <Textarea label="Notes" value={form.notes} onValueChange={(notes) => setForm({ ...form, notes })} maxLength={3000} minRows={3} />
          <Switch checked={form.is_active} onCheckedChange={(is_active) => setForm({ ...form, is_active })} label="Works here now" description="Turn off when they leave. Their record stays for your files." />
        </form>
      </Sheet>

      <Sheet open={viewing !== null} title={viewing?.name ?? ''} description="Read only. The owner manages employee records." onClose={close} footer={<Button type="button" variant="ghost" onClick={close}>Close</Button>}>
        {viewing && (
          <dl className="grid gap-4 text-sm">
            {([
              ['Position', viewing.position],
              ['Employment', employmentLabels[viewing.employment_type]],
              ['Paid', payLabels[viewing.pay_basis]],
              ['Phone', viewing.phone],
              ['Emergency contact', [viewing.emergency_contact_name, viewing.emergency_contact_phone].filter(Boolean).join(' · ') || null],
              ['Started', viewing.start_date],
              ['Last day', viewing.end_date],
              ['Staff login', viewing.login_email],
            ] as [string, string | null][]).map(([label, value]) => (
              <div key={label}><dt className="text-[13px] text-fg-muted">{label}</dt><dd className="mt-0.5 break-words">{value || '—'}</dd></div>
            ))}
          </dl>
        )}
      </Sheet>
    </div>
  )
}
