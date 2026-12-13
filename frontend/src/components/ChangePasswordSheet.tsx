import { useState, type FormEvent } from 'react'
import { api } from '../api'
import { Sheet } from './Sheet'
import { AlertBanner } from './uistacks/alert-banner'
import { Button } from './uistacks/button'
import { PasswordInput } from './uistacks/password-input'

const rules = [{ label: 'At least 12 characters', test: (value: string) => value.length >= 12 }]

type Props = {
  open: boolean
  onClose: () => void
  /** When set, the owner is choosing a new password for this teammate and no current password is needed. */
  teammate?: { id: number, name: string } | null
  onDone: (message: string) => void
}

/** One panel for both cases: "change my password" and "set a new password for a teammate". */
export function ChangePasswordSheet({ open, onClose, teammate = null, onDone }: Props) {
  const [current, setCurrent] = useState('')
  const [next, setNext] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  function close() {
    if (busy) return
    setCurrent('')
    setNext('')
    setError('')
    onClose()
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      if (teammate) await api.resetStaffPassword(teammate.id, next)
      else await api.changePassword(current, next)
      onDone(teammate ? `${teammate.name} has a new password and was signed out everywhere.` : 'Your password was changed. Other devices were signed out.')
      setCurrent('')
      setNext('')
      onClose()
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not change the password.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Sheet
      open={open}
      title={teammate ? `New password for ${teammate.name}` : 'Change your password'}
      description={teammate ? 'They will be signed out on every device and must use this one next time.' : 'Your other devices are signed out. This one stays signed in.'}
      onClose={close}
      footer={<>
        <Button type="button" variant="ghost" disabled={busy} onClick={close}>Cancel</Button>
        <Button type="submit" form="password-form" loading={busy}>{teammate ? 'Set password' : 'Change password'}</Button>
      </>}
    >
      {error && <AlertBanner variant="danger" title="Could not change the password" className="mb-4">{error}</AlertBanner>}
      <form id="password-form" className="grid gap-5" onSubmit={(event) => void submit(event)}>
        {!teammate && <PasswordInput label="Current password" placeholder="Your current password" meter={false} rules={[]} value={current} onValueChange={setCurrent} required autoComplete="current-password" />}
        <PasswordInput label="New password" placeholder="At least 12 characters" value={next} onValueChange={setNext} required minLength={12} autoComplete="new-password" rules={rules} hint={teammate ? 'Share it with them privately.' : undefined} />
      </form>
    </Sheet>
  )
}
