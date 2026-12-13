import { useCallback, useEffect, useRef, useState } from 'react'
import { ArrowLeft, Camera, Delete, LogIn, LogOut, ShieldCheck } from 'lucide-react'
import { ApiError, api, type Branding, type KioskPerson } from '../api'
import { brandStyle } from '../brand'
import { KIOSK_TOKEN_KEY } from '../kiosk'
import { AlertBanner } from './uistacks/alert-banner'
import { Avatar } from './uistacks/avatar'
import { Badge } from './uistacks/badge'
import { Button } from './uistacks/button'
import { EmptyState } from './uistacks/empty-state'
import { card } from './ui'

const keys = ['1', '2', '3', '4', '5', '6', '7', '8', '9']

/** Shrinks a camera frame or a photo file to a small JPEG so it uploads quickly and stays under the server limit. */
async function toJpeg(source: CanvasImageSource, width: number, height: number): Promise<Blob> {
  const scale = Math.min(1, 640 / Math.max(width, height))
  const canvas = document.createElement('canvas')
  canvas.width = Math.round(width * scale)
  canvas.height = Math.round(height * scale)
  canvas.getContext('2d')!.drawImage(source, 0, 0, canvas.width, canvas.height)
  return new Promise((resolve, reject) => canvas.toBlob((blob) => blob ? resolve(blob) : reject(new Error('Could not take the photo.')), 'image/jpeg', 0.8))
}

/** The shop tablet: tap your name, enter your PIN, look at the camera. The server records the time. */
export function KioskPage() {
  const [token, setToken] = useState(() => localStorage.getItem(KIOSK_TOKEN_KEY))
  const [people, setPeople] = useState<KioskPerson[] | null>(null)
  const [device, setDevice] = useState('')
  const [picked, setPicked] = useState<KioskPerson | null>(null)
  const [pin, setPin] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [done, setDone] = useState<{ name: string, action: 'in' | 'out', at: string } | null>(null)
  const [cameraFailed, setCameraFailed] = useState(false)
  const [fallbackPhoto, setFallbackPhoto] = useState<File | null>(null)
  const [now, setNow] = useState(() => new Date())
  const [branding, setBranding] = useState<Branding | null>(null)
  const video = useRef<HTMLVideoElement>(null)
  const stream = useRef<MediaStream | null>(null)

  const load = useCallback(async (current: string) => {
    try {
      const result = await api.kioskPeople(current)
      setPeople(result.people)
      setDevice(result.device)
      setError('')
    } catch (caught) {
      if (caught instanceof ApiError && caught.status === 401) {
        localStorage.removeItem(KIOSK_TOKEN_KEY)
        setToken(null)
      } else {
        setError(caught instanceof Error ? caught.message : 'Could not load the team.')
        setPeople((current) => current ?? [])
      }
    }
  }, [])

  useEffect(() => { if (token) void api.csrf().then(() => load(token)) }, [token, load])
  useEffect(() => { void api.branding().then(setBranding).catch(() => {}) }, [])
  useEffect(() => {
    const timer = window.setInterval(() => setNow(new Date()), 15000)
    return () => window.clearInterval(timer)
  }, [])

  function stopCamera() {
    stream.current?.getTracks().forEach((track) => track.stop())
    stream.current = null
  }

  useEffect(() => {
    if (!picked) return
    let active = true
    setCameraFailed(false)
    setFallbackPhoto(null)
    if (!navigator.mediaDevices?.getUserMedia) { setCameraFailed(true); return }
    navigator.mediaDevices.getUserMedia({ video: { facingMode: 'user', width: { ideal: 640 } }, audio: false }).then((media) => {
      if (!active) { media.getTracks().forEach((track) => track.stop()); return }
      stream.current = media
      if (video.current) { video.current.srcObject = media; void video.current.play().catch(() => {}) }
    }).catch(() => { if (active) setCameraFailed(true) })
    return () => { active = false; stopCamera() }
  }, [picked])

  useEffect(() => {
    if (!done) return
    const timer = window.setTimeout(() => { setDone(null); if (token) void load(token) }, 3500)
    return () => window.clearTimeout(timer)
  }, [done, token, load])

  function back() {
    setPicked(null)
    setPin('')
    setError('')
  }

  async function submit() {
    if (!picked || !token || pin.length < 4 || busy) return
    setBusy(true)
    setError('')
    try {
      let photo: Blob
      if (fallbackPhoto) {
        const bitmap = await createImageBitmap(fallbackPhoto)
        photo = await toJpeg(bitmap, bitmap.width, bitmap.height)
      } else if (video.current && video.current.videoWidth > 0) {
        photo = await toJpeg(video.current, video.current.videoWidth, video.current.videoHeight)
      } else {
        throw new Error('The camera is not ready yet. Look at the screen and try again.')
      }
      const action = picked.clocked_in ? 'out' : 'in'
      const result = await api.kioskPunch(token, picked.id, pin, action, photo)
      setDone(result)
      back()
    } catch (caught) {
      setPin('')
      if (caught instanceof ApiError && caught.status === 401) { localStorage.removeItem(KIOSK_TOKEN_KEY); setToken(null) }
      setError(caught instanceof Error ? caught.message : 'Could not clock you in.')
    } finally { setBusy(false) }
  }

  const clock = now.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  const dateLabel = now.toLocaleDateString([], { weekday: 'long', day: 'numeric', month: 'long' })
  const brandName = branding?.name ?? 'F&B System'
  const logo = branding?.logo_version ? `/api/v1/business/logo?v=${branding.logo_version}` : '/cafe-logo.png'
  const theme = brandStyle(branding?.brand_color ?? '#25613b')
  const shell = 'mx-auto flex min-h-dvh w-full max-w-5xl flex-col gap-6 px-4 pb-8 pt-5 sm:px-8 sm:pt-7'
  const atWork = people?.filter((person) => person.clocked_in).length ?? 0
  const firstName = (name: string) => name.split(' ')[0]

  if (!token) {
    return (
      <div className="min-h-dvh bg-subtle text-fg" style={theme}><div className={shell}>
        <div className="grid flex-1 place-items-center">
          <EmptyState variant="first-use" title="This tablet is not set up for clock-in" description="The owner signs in to the staff app on this tablet, opens HR, Attendance, and chooses “Use this device as the clock-in tablet”." primaryAction={{ label: 'Open the staff app', onClick: () => { window.location.href = '/' } }} />
        </div>
      </div></div>
    )
  }

  if (done) {
    const greeting = done.action === 'in' ? `Have a great shift, ${firstName(done.name)}` : `See you next time, ${firstName(done.name)}`
    return (
      <div className="grid min-h-dvh place-items-center bg-subtle p-6 text-fg" style={theme}>
        <div className={`${card} grid w-full max-w-md justify-items-center gap-4 overflow-hidden p-8 pb-10 text-center`} role="status">
          <span className="grid size-20 place-items-center rounded-full bg-success-soft text-success-text [&>svg]:size-9">{done.action === 'in' ? <LogIn /> : <LogOut />}</span>
          <div className="grid gap-1">
            <p className="text-sm font-medium text-success-text">{done.action === 'in' ? 'Clocked in' : 'Clocked out'} · {new Date(done.at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}</p>
            <h1 className="text-[28px] font-semibold leading-9 tracking-[-0.02em]">{greeting}</h1>
          </div>
          <Avatar name={done.name} size="lg" />
          <div className="mt-2 h-1 w-40 overflow-hidden rounded-full bg-muted" aria-hidden="true"><div className="kiosk-countdown h-full rounded-full bg-success" /></div>
        </div>
      </div>
    )
  }

  return (
    <div className="min-h-dvh bg-subtle text-fg" style={theme}>
      <div className={shell}>
        <header className="flex items-center justify-between gap-4">
          <div className="flex min-w-0 items-center gap-3">
            <img src={logo} alt="" className="size-11 flex-none rounded-[14px] bg-surface object-cover shadow-[var(--shadow-control)]" />
            <div className="min-w-0">
              <p className="truncate text-[15px] font-semibold leading-5 tracking-[-0.01em]">{brandName}</p>
              <p className="truncate text-[13px] leading-5 text-fg-muted">{device || 'Clock-in tablet'}</p>
            </div>
          </div>
          <div className="flex-none text-right" aria-label="Current time">
            <p className="text-[32px] font-semibold leading-9 tabular-nums tracking-[-0.02em] sm:text-4xl sm:leading-10">{clock}</p>
            <p className="text-[13px] leading-5 text-fg-muted">{dateLabel}</p>
          </div>
        </header>

        {error && <AlertBanner variant="danger" title={error} />}

        {!picked && (
          <section className="grid gap-5" aria-labelledby="kiosk-title">
            <div className="flex flex-wrap items-end justify-between gap-3">
              <div>
                <h1 id="kiosk-title" className="text-[28px] font-semibold leading-9 tracking-[-0.02em]">Who is clocking in?</h1>
                <p className="mt-1 text-sm leading-5 text-fg-muted">Tap your name, then enter your PIN.</p>
              </div>
              {people && people.length > 0 && <Badge tone={atWork > 0 ? 'success' : 'neutral'} size="md" dot>{atWork} of {people.length} at work</Badge>}
            </div>
            {people === null
              ? <p className="text-sm text-fg-muted" role="status">Loading…</p>
              : people.length === 0
                ? <div className={`${card} grid place-items-center p-6`}><EmptyState variant="first-use" size="sm" title="No one can clock in yet" description="Ask the owner to give each person a PIN in HR, Employees." /></div>
                : <ul className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
                  {people.map((person) => (
                    <li key={person.id}>
                      <button
                        type="button"
                        onClick={() => { setPicked(person); setPin(''); setError('') }}
                        className={`${card} flex min-h-44 w-full flex-col items-center justify-center gap-3 p-4 text-center outline-none transition-[transform,box-shadow] active:scale-[0.98] focus-visible:shadow-[0_0_0_2px_var(--select)] motion-reduce:transition-none ${person.clocked_in ? 'shadow-[0_0_0_2px_color-mix(in_srgb,var(--select)_40%,transparent)]' : 'hover:shadow-[var(--shadow-card-hover,var(--shadow-card))]'}`}
                      >
                        <Avatar name={person.name} size="xl" status={person.clocked_in ? 'online' : undefined} />
                        <span className="grid gap-1">
                          <span className="break-words text-base font-semibold leading-5 tracking-[-0.01em]">{person.name}</span>
                          <span className={`text-[13px] leading-4 ${person.clocked_in ? 'font-medium text-success-text' : 'text-fg-muted'}`}>{person.clocked_in ? 'At work · tap to clock out' : 'Tap to clock in'}</span>
                        </span>
                      </button>
                    </li>
                  ))}
                </ul>}
          </section>
        )}

        {picked && (
          <section className="grid gap-4" aria-labelledby="kiosk-title">
            <div><Button variant="ghost" leadingIcon={<ArrowLeft />} disabled={busy} onClick={back}>Back to the team</Button></div>
            <div className="grid gap-5 md:grid-cols-2">
              <div className={`${card} grid content-start gap-4 p-5`}>
                <div className="flex items-center gap-3">
                  <Avatar name={picked.name} size="lg" />
                  <div className="min-w-0">
                    <h1 id="kiosk-title" className="break-words text-xl font-semibold leading-7 tracking-[-0.01em]">Hi, {firstName(picked.name)}</h1>
                    <p className="text-[13px] leading-5 text-fg-muted">{picked.clocked_in ? 'You are clocked in. Clock out when you are leaving.' : 'Look at the camera and enter your PIN.'}</p>
                  </div>
                </div>
                {cameraFailed
                  ? (
                    <div className="grid gap-3 rounded-2xl bg-subtle p-4 text-sm">
                      <p className="leading-5 text-fg-muted">The camera could not start. {window.isSecureContext ? 'Allow camera access for this page.' : 'This page must be opened over HTTPS for the camera to work.'} You can take the photo with the tablet’s camera app instead.</p>
                      <label className="inline-flex min-h-12 cursor-pointer items-center justify-center gap-2 rounded-xl bg-surface px-4 text-sm font-medium shadow-[var(--shadow-control)] focus-within:ring-2 focus-within:ring-[var(--select)]">
                        <Camera size={18} aria-hidden="true" />{fallbackPhoto ? 'Photo ready. Take another' : 'Take a photo'}
                        <input type="file" accept="image/*" capture="user" className="sr-only" onChange={(event) => setFallbackPhoto(event.target.files?.[0] ?? null)} />
                      </label>
                    </div>
                  )
                  : <div className="relative overflow-hidden rounded-2xl bg-subtle">
                    <video ref={video} muted playsInline className="aspect-[4/3] w-full -scale-x-100 object-cover" aria-label="Your camera preview" />
                    <span className="absolute left-3 top-3"><Badge tone="neutral" variant="solid" size="sm" icon={<Camera />}>Camera on</Badge></span>
                  </div>}
                <p className="flex items-start gap-2 text-xs leading-5 text-fg-muted"><ShieldCheck size={16} className="mt-0.5 flex-none" aria-hidden="true" />A photo is taken to confirm it is really you. Only managers can see it, and it is deleted after 90 days.</p>
              </div>

              <div className={`${card} grid content-start gap-5 p-5`}>
                <div className="grid justify-items-center gap-3">
                  <p className="text-sm font-medium text-fg-muted">Enter your PIN</p>
                  <div className="flex justify-center gap-3.5" role="status" aria-label={`${pin.length} digits entered`}>
                    {Array.from({ length: 6 }, (_, index) => <span key={index} className={`size-4 rounded-full transition-colors duration-150 motion-reduce:transition-none ${index < pin.length ? 'bg-[var(--select)]' : 'bg-border'}`} />)}
                  </div>
                </div>
                <div className="grid grid-cols-3 gap-2.5">
                  {keys.map((key) => <PadKey key={key} label={key} disabled={busy} onPress={() => { setError(''); setPin((current) => current.length < 6 ? current + key : current) }} />)}
                  <PadKey label="Clear" quiet disabled={busy || pin.length === 0} onPress={() => setPin('')} />
                  <PadKey label="0" disabled={busy} onPress={() => { setError(''); setPin((current) => current.length < 6 ? current + '0' : current) }} />
                  <PadKey label={<Delete size={22} aria-label="Delete last digit" />} quiet disabled={busy || pin.length === 0} onPress={() => setPin((current) => current.slice(0, -1))} />
                </div>
                <Button size="xl" loading={busy} disabled={pin.length < 4 || (cameraFailed && !fallbackPhoto)} leadingIcon={picked.clocked_in ? <LogOut /> : <LogIn />} onClick={() => void submit()}>
                  {picked.clocked_in ? 'Clock out' : 'Clock in'}
                </Button>
              </div>
            </div>
          </section>
        )}
      </div>
    </div>
  )
}

function PadKey({ label, onPress, disabled, quiet = false }: { label: React.ReactNode, onPress: () => void, disabled: boolean, quiet?: boolean }) {
  return (
    <button
      type="button"
      disabled={disabled}
      onClick={onPress}
      className={`grid h-16 place-items-center rounded-2xl outline-none transition-[background-color,transform] focus-visible:ring-2 focus-visible:ring-[var(--select)] active:scale-95 disabled:opacity-40 motion-reduce:transition-none ${quiet ? 'bg-transparent text-fg-muted hover:bg-subtle' : 'bg-subtle text-2xl font-medium hover:bg-muted'}`}
    >
      {typeof label === 'string' && label.length > 1 ? <span className="text-sm font-medium">{label}</span> : label}
    </button>
  )
}
