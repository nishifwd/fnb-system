import { useState, type FormEvent } from 'react'
import { Mail } from 'lucide-react'
import { api, type StaffUser } from '../api'
import { AlertBanner } from './uistacks/alert-banner'
import { Button } from './uistacks/button'
import { Input } from './uistacks/input'
import { PasswordInput } from './uistacks/password-input'
import { card, pageTitle } from './ui'

export function LoginScreen({ onLogin }: { onLogin: (user: StaffUser) => Promise<void> }) {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      const user = await api.login(email, password)
      await onLogin(user)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not sign in.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <main className="grid min-h-dvh place-items-center bg-subtle px-4 py-8 text-fg">
      <form className={`${card} grid w-full min-w-0 max-w-[420px] gap-5 p-6 sm:p-8`} onSubmit={(event) => void submit(event)}>
        <div className="grid justify-items-center gap-3 text-center">
          <span className="grid size-12 place-items-center rounded-[16px] bg-select-soft text-[var(--select)]" aria-hidden="true">
            <img src="/cafe-logo.png" className="size-full rounded-[16px] object-cover" alt="" />
          </span>
          <div className="min-w-0">
            <p className="text-[13px] text-fg-muted">Staff access</p>
            <h1 className={pageTitle}>Welcome back</h1>
            <p className="mt-1 text-sm leading-5 text-fg-muted">Sign in to your restaurant workspace.</p>
          </div>
        </div>

        {error && <AlertBanner variant="danger" title="Could not sign in">{error}</AlertBanner>}

        <Input
          label="Email"
          type="email"
          leadingIcon={<Mail />}
          autoComplete="username"
          placeholder="name@example.com"
          value={email}
          onValueChange={setEmail}
          required
        />
        <PasswordInput
          label="Password"
          placeholder="Your password"
          autoComplete="current-password"
          meter={false}
          value={password}
          onValueChange={setPassword}
          required
        />
        <Button type="submit" size="xl" className="w-full" loading={busy}>{busy ? 'Signing in…' : 'Sign in'}</Button>
      </form>
    </main>
  )
}
