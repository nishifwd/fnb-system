import { useEffect, useState, type FormEvent } from 'react'
import { KeyRound, Pencil, Trash2, UserPlus } from 'lucide-react'
import { api, type StaffInput, type StaffRole, type StaffUpdate, type StaffUser } from '../api'
import { ChangePasswordSheet } from './ChangePasswordSheet'
import { Sheet } from './Sheet'
import { AlertBanner } from './uistacks/alert-banner'
import { Avatar } from './uistacks/avatar'
import { Badge, type BadgeTone } from './uistacks/badge'
import { Button } from './uistacks/button'
import { EmptyState } from './uistacks/empty-state'
import { IconButton } from './uistacks/icon-button'
import { Input } from './uistacks/input'
import { PasswordInput } from './uistacks/password-input'
import { RadioGroup } from './uistacks/radio-group'
import { Skeleton } from './uistacks/skeleton'
import { card, pageLead, pageTitle } from './ui'

const roles: { value: StaffRole, label: string, description: string, tone: BadgeTone }[] = [
  { value: 'owner', label: 'Owner', description: 'Full access, including adding and removing staff.', tone: 'accent' },
  { value: 'manager', label: 'Manager', description: 'Runs the restaurant: menu, tables, orders, kitchen, billing, bookings and the dashboard.', tone: 'neutral' },
  { value: 'waiter', label: 'Waiter', description: 'Takes orders, records payments and handles bookings.', tone: 'success' },
  { value: 'kitchen', label: 'Kitchen', description: 'Sees the preparation board and updates tickets.', tone: 'warning' },
]
const roleOf = (role: StaffRole) => roles.find((entry) => entry.value === role) ?? roles[2]
const roleRank = (role: StaffRole) => roles.findIndex((entry) => entry.value === role)
const byRoleThenName = (a: StaffUser, b: StaffUser) => roleRank(a.role) - roleRank(b.role) || a.name.localeCompare(b.name)
const emptyForm = (): StaffInput => ({ name: '', email: '', role: 'waiter', password: '' })
const passwordRules = [{ label: 'At least 12 characters', test: (value: string) => value.length >= 12 }]

export function StaffManager() {
  const [staff, setStaff] = useState<StaffUser[] | null>(null)
  const [form, setForm] = useState<StaffInput>(emptyForm)
  const [open, setOpen] = useState(false)
  const [editing, setEditing] = useState<StaffUser | null>(null)
  const [resetFor, setResetFor] = useState<StaffUser | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')

  useEffect(() => {
    void api.staff().then(setStaff).catch((caught) => {
      setStaff([])
      setError(caught instanceof Error ? caught.message : 'Could not load staff.')
    })
  }, [])

  function openForm(member: StaffUser | null = null) {
    setEditing(member)
    setForm(member ? { name: member.name, email: member.email, role: member.role === 'owner' ? 'manager' : member.role, password: '' } : emptyForm())
    setError('')
    setMessage('')
    setOpen(true)
  }

  function closeForm() {
    if (busy) return
    setOpen(false)
    setError('')
  }

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setError('')
    setMessage('')
    try {
      if (editing) {
        const update: StaffUpdate = { name: form.name, email: form.email, ...(editing.role !== 'owner' && { role: form.role }) }
        const saved = await api.updateStaff(editing.id, update)
        setStaff((current) => (current ?? []).map((member) => member.id === saved.id ? saved : member))
        setOpen(false)
        setMessage(`${saved.name} was updated.`)
        return
      }
      const created = await api.createStaff(form)
      setStaff((current) => [...(current ?? []), created].sort(byRoleThenName))
      setForm(emptyForm())
      setOpen(false)
      setMessage(`${created.name} can now sign in.`)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : editing ? 'Could not update staff.' : 'Could not add staff.')
    } finally {
      setBusy(false)
    }
  }

  async function remove(user: StaffUser) {
    if (!window.confirm(`Remove ${user.name}'s access?`)) return
    setBusy(true)
    setError('')
    setMessage('')
    try {
      await api.deleteStaff(user.id)
      setStaff((current) => (current ?? []).filter((member) => member.id !== user.id))
      setMessage(`${user.name} was removed.`)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not remove staff.')
    } finally {
      setBusy(false)
    }
  }

  const members = [...(staff ?? [])].sort(byRoleThenName)
  const onlyOwner = staff !== null && members.every((member) => member.role === 'owner')

  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-6">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <p className="text-[13px] text-fg-muted">Owner settings</p>
          <h1 className={pageTitle}>Staff</h1>
          <p className={pageLead}>Add teammates and choose what each of them can do.</p>
        </div>
        <Button leadingIcon={<UserPlus />} onClick={() => openForm()}>Add staff member</Button>
      </header>

      {!open && error && <AlertBanner variant="danger" title="Something went wrong">{error}</AlertBanner>}
      {message && <AlertBanner key={message} variant="success" title={message} dismissible onOpenChange={(visible) => { if (!visible) setMessage('') }} />}

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {roles.map((role) => (
          <div key={role.value} className={`${card} flex flex-col gap-2 p-5`}>
            <div className="flex items-center justify-between gap-2">
              <Badge tone={role.tone}>{role.label}</Badge>
              <span className="text-[22px] font-medium leading-7 tabular-nums">{staff === null ? '–' : members.filter((member) => member.role === role.value).length}</span>
            </div>
            <p className="text-[13px] leading-5 text-fg-muted">{role.description}</p>
          </div>
        ))}
      </div>

      <section className={`${card} overflow-hidden`} aria-label="Team">
        <div className="border-b border-border px-4 py-3 sm:px-5">
          <h2 className="text-sm font-semibold">Team <span className="ml-1 font-normal text-fg-muted">{staff?.length ?? ''}</span></h2>
        </div>
        {staff === null
          ? <div className="grid gap-3 p-5" role="status" aria-label="Loading team">{[0, 1, 2].map((index) => <Skeleton key={index} shape="block" height={52} radius={14} />)}</div>
          : <ul className="divide-y divide-border">
            {members.map((member) => (
              <li key={member.id} className="flex items-center gap-3 px-4 py-3 sm:px-5">
                <Avatar name={member.name} size="md" />
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium">{member.name}</p>
                  <p className="truncate text-[13px] text-fg-muted">{member.email}</p>
                </div>
                <Badge tone={roleOf(member.role).tone}>{roleOf(member.role).label}</Badge>
                <IconButton aria-label={`Edit ${member.name}`} variant="ghost" disabled={busy} onClick={() => openForm(member)}><Pencil /></IconButton>
                {member.role !== 'owner' && <IconButton aria-label={`New password for ${member.name}`} variant="ghost" disabled={busy} onClick={() => setResetFor(member)}><KeyRound /></IconButton>}
                {member.role !== 'owner'
                  ? <IconButton aria-label={`Remove ${member.name}`} variant="ghost" className="text-danger-text" disabled={busy} onClick={() => void remove(member)}><Trash2 /></IconButton>
                  : <span className="size-9 flex-none" aria-hidden="true" />}
              </li>
            ))}
          </ul>}
        {onlyOwner && <EmptyState className="mx-auto px-4 py-8" size="sm" variant="first-use" title="It is just you so far" description="Add a waiter or kitchen account so your team can sign in on their own devices." primaryAction={{ label: 'Add staff member', onClick: () => openForm() }} />}
      </section>

      <ChangePasswordSheet open={resetFor !== null} teammate={resetFor} onClose={() => setResetFor(null)} onDone={setMessage} />

      <Sheet
        open={open}
        title={editing ? `Edit ${editing.name}` : 'Add staff member'}
        description={editing ? 'Changes apply the next time they open the app.' : 'They sign in with this email and password.'}
        onClose={closeForm}
        footer={<>
          <Button type="button" variant="ghost" disabled={busy} onClick={closeForm}>Cancel</Button>
          <Button type="submit" form="staff-form" loading={busy}>{editing ? 'Save changes' : 'Add staff member'}</Button>
        </>}
      >
        {error && <AlertBanner variant="danger" title={editing ? 'Could not save changes' : 'Could not add this person'} className="mb-4">{error}</AlertBanner>}
        <form id="staff-form" className="grid gap-5" onSubmit={(event) => void save(event)}>
          <Input label="Name" value={form.name} onValueChange={(name) => setForm({ ...form, name })} required maxLength={255} placeholder="e.g. Aina Rahman" autoComplete="off" />
          <Input label="Email" type="email" value={form.email} onValueChange={(email) => setForm({ ...form, email })} required maxLength={255} placeholder="name@example.com" autoComplete="off" hint="Used to sign in. Each email can only be used once." />
          {editing?.role !== 'owner' && <RadioGroup
            label="Role"
            layout="cards"
            value={form.role}
            onValueChange={(role) => setForm({ ...form, role: role as StaffInput['role'] })}
            options={roles.filter((role) => role.value !== 'owner').map((role) => ({ value: role.value, label: role.label, description: role.description }))}
          />}
          {!editing && <PasswordInput label="Password" value={form.password} onValueChange={(password) => setForm({ ...form, password })} required minLength={12} autoComplete="new-password" rules={passwordRules} hint="Share it with them privately." />}
        </form>
      </Sheet>
    </div>
  )
}
