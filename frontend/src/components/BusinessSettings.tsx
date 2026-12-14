import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { AnimatePresence, motion, useReducedMotion } from 'motion/react'
import { Check, ImagePlus, MessageCircle, Palette, Percent, QrCode, ShoppingBag, Store, Trash2, Upload, UtensilsCrossed, X } from 'lucide-react'
import { api, dayKeys, type BusinessProfile, type DayKey, type HalalStatus, type OpeningHours } from '../api'
import { brandStyle } from '../brand'
import { AlertBanner } from './uistacks/alert-banner'
import { Badge } from './uistacks/badge'
import { Button } from './uistacks/button'
import { IconButton } from './uistacks/icon-button'
import { Input } from './uistacks/input'
import { RadioGroup } from './uistacks/radio-group'
import { Switch } from './uistacks/switch'
import { Textarea } from './uistacks/textarea'
import { card, pageLead, pageTitle } from './ui'

type Props = {
  profile: BusinessProfile | null
  onChanged: () => Promise<void>
}

type Values = {
  name: string
  phone: string
  address: string
  currency: string
  serviceMode: BusinessProfile['service_mode']
  serviceChargeRate: string
  taxRate: string
  brandColor: string
  timezone: string
  hours: OpeningHours
  halalStatus: HalalStatus
  halalNote: string
  about: string
}

type Action = 'form' | 'logo' | 'qr' | null

const dayNames: Record<DayKey, string> = { mon: 'Monday', tue: 'Tuesday', wed: 'Wednesday', thu: 'Thursday', fri: 'Friday', sat: 'Saturday', sun: 'Sunday' }
const halalOptions: { value: HalalStatus, label: string, description: string }[] = [
  { value: 'not_stated', label: 'Not stated', description: 'The assistant tells customers to ask staff.' },
  { value: 'certified', label: 'Halal certified', description: 'You hold a halal certificate.' },
  { value: 'muslim_friendly', label: 'Muslim-friendly', description: 'Not certified.' },
  { value: 'no_pork_no_lard', label: 'No pork, no lard', description: 'Not certified.' },
]
const serviceModes: { value: BusinessProfile['service_mode'], label: string, description: string, icon: ReactNode }[] = [
  { value: 'both', label: 'Dine-in and takeaway', description: 'Guests can eat at a table or order to take away.', icon: <span className="flex gap-1"><UtensilsCrossed className="size-4 text-fg-muted" aria-hidden="true" /><ShoppingBag className="size-4 text-fg-muted" aria-hidden="true" /></span> },
  { value: 'dine_in', label: 'Dine-in only', description: 'Orders are always for a table.', icon: <UtensilsCrossed className="size-4 text-fg-muted" aria-hidden="true" /> },
  { value: 'takeaway', label: 'Takeaway only', description: 'Orders are always collected by the guest.', icon: <ShoppingBag className="size-4 text-fg-muted" aria-hidden="true" /> },
]
const swatches = ['#173e31', '#25613b', '#0f5f8c', '#7a2e3a', '#b4540a', '#374151']
const imageTypes = 'image/png,image/jpeg,image/webp'

function initialHours(saved: OpeningHours | null | undefined): OpeningHours {
  return Object.fromEntries(dayKeys.map((day) => [day, saved?.[day] ?? { closed: false, open: '10:00', close: '22:00' }])) as OpeningHours
}

function initialValues(profile: BusinessProfile | null): Values {
  return {
    name: profile?.name ?? '',
    phone: profile?.phone ?? '',
    address: profile?.address ?? '',
    currency: profile?.currency ?? 'MYR',
    serviceMode: profile?.service_mode ?? 'both',
    serviceChargeRate: profile?.service_charge_rate ?? '0',
    taxRate: profile?.tax_rate ?? '0',
    brandColor: profile?.brand_color ?? '#173e31',
    timezone: profile?.timezone ?? 'Asia/Kuala_Lumpur',
    hours: initialHours(profile?.opening_hours),
    halalStatus: profile?.halal_status ?? 'not_stated',
    halalNote: profile?.halal_note ?? '',
    about: profile?.about ?? '',
  }
}

function useObjectUrl(file: File | null) {
  const [url, setUrl] = useState<string | null>(null)
  useEffect(() => {
    // The effect owns an outside resource (a blob URL), so setting state here is on purpose.
    /* oxlint-disable-next-line react/set-state-in-effect */
    if (!file) { setUrl(null); return }
    const next = URL.createObjectURL(file)
    setUrl(next)
    return () => URL.revokeObjectURL(next)
  }, [file])
  return url
}

const foreground = (color: string) => String((brandStyle(color) as Record<string, unknown>)['--brand-foreground'])
const asRate = (value: string) => { const rate = Number(value); return Number.isFinite(rate) ? rate : 0 }
const fileSize = (bytes: number) => bytes < 1024 * 1024 ? `${Math.max(1, Math.round(bytes / 1024))} KB` : `${(bytes / 1024 / 1024).toFixed(1)} MB`

function Section({ id, icon, title, description, children }: { id: string, icon: ReactNode, title: string, description: string, children: ReactNode }) {
  return (
    <section aria-labelledby={`${id}-title`} className={`${card} min-w-0`}>
      <header className="flex items-start gap-3 border-b border-border px-4 py-4 sm:px-6">
        <span className="grid size-10 flex-none place-items-center rounded-[14px] bg-select-soft text-select-text [&>svg]:size-5" aria-hidden="true">{icon}</span>
        <div className="min-w-0">
          <h2 id={`${id}-title`} className="text-base font-semibold leading-6">{title}</h2>
          <p className="text-[13px] leading-5 text-fg-muted">{description}</p>
        </div>
      </header>
      <div className="grid gap-5 px-4 py-5 sm:px-6">{children}</div>
    </section>
  )
}

type ImageUploadProps = {
  title: string
  hint: string
  alt: string
  currentSrc: string | null
  file: File | null
  onFile: (file: File | null) => void
  onUpload: () => void
  onRemove: () => void
  uploadLabel: string
  removeLabel: string
  uploading: boolean
  disabled: boolean
  locked: string | null
  large?: boolean
}

function ImageUpload({ title, hint, alt, currentSrc, file, onFile, onUpload, onRemove, uploadLabel, removeLabel, uploading, disabled, locked, large }: ImageUploadProps) {
  const input = useRef<HTMLInputElement>(null)
  const pending = useObjectUrl(file)
  const shown = pending ?? currentSrc
  const size = large ? 'size-40' : 'size-28'

  useEffect(() => {
    if (!file && input.current) input.current.value = ''
  }, [file])

  return (
    <div className="grid gap-3">
      <div>
        <h3 className="text-sm font-medium">{title}</h3>
        <p className="text-[13px] leading-5 text-fg-muted">{hint}</p>
      </div>
      <div className="flex flex-col gap-4 sm:flex-row sm:items-center">
        <div className={`relative grid ${size} flex-none place-items-center overflow-hidden rounded-[20px] ${shown ? 'border border-border bg-white' : 'border border-dashed border-border bg-subtle'}`}>
          {shown
            ? <img src={shown} alt={pending ? `New ${alt} (not uploaded yet)` : alt} className="size-full object-contain p-2" />
            : <ImagePlus className="size-7 text-fg-subtle" aria-hidden="true" />}
        </div>
        <div className="grid min-w-0 gap-3">
          {file
            ? <div className="min-w-0">
              <Badge tone="warning" size="md" dot>Not uploaded yet</Badge>
              <p className="mt-1 truncate text-sm font-medium">{file.name}</p>
              <p className="text-[13px] text-fg-muted">{fileSize(file.size)}</p>
            </div>
            : <p className="text-[13px] leading-5 text-fg-muted">{currentSrc ? 'This is what is shown now.' : 'Nothing uploaded yet.'} PNG, JPG or WebP, up to 2 MB.</p>}
          <input ref={input} type="file" accept={imageTypes} hidden aria-label={title} onChange={(event) => onFile(event.target.files?.[0] ?? null)} />
          <div className="flex flex-wrap gap-2">
            {file
              ? <>
                <Button type="button" size="sm" leadingIcon={<Upload />} loading={uploading} disabled={disabled || locked !== null} onClick={onUpload}>{uploadLabel}</Button>
                <Button type="button" size="sm" variant="ghost" disabled={disabled} onClick={() => onFile(null)}>Cancel</Button>
              </>
              : <>
                <Button type="button" size="sm" variant="outline" leadingIcon={<ImagePlus />} disabled={disabled || locked !== null} onClick={() => input.current?.click()}>{currentSrc ? 'Choose another image' : 'Choose image'}</Button>
                {currentSrc && <Button type="button" size="sm" variant="ghost" className="text-danger-text" leadingIcon={<Trash2 />} disabled={disabled} onClick={onRemove}>{removeLabel}</Button>}
              </>}
          </div>
          {locked && <p className="text-[13px] leading-5 text-fg-muted">{locked}</p>}
        </div>
      </div>
    </div>
  )
}

export function BusinessSettings({ profile, onChanged }: Props) {
  const [saved, setSaved] = useState(() => initialValues(profile))
  const [values, setValues] = useState(saved)
  const [logoFile, setLogoFile] = useState<File | null>(null)
  const [logoVersion, setLogoVersion] = useState(0)
  const [qrFile, setQrFile] = useState<File | null>(null)
  const [qrVersion, setQrVersion] = useState(0)
  const [action, setAction] = useState<Action>(null)
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  const reduceMotion = useReducedMotion()

  const busy = action !== null
  const dirty = !profile || JSON.stringify(values) !== JSON.stringify(saved)
  const showBar = dirty || busy || message !== '' || error !== ''

  useEffect(() => {
    if (!message) return
    const timer = window.setTimeout(() => setMessage(''), 5000)
    return () => window.clearTimeout(timer)
  }, [message])

  function set<K extends keyof Values>(key: K, value: Values[K]) {
    setValues((current) => ({ ...current, [key]: value }))
    setMessage('')
  }

  function setDay(day: DayKey, patch: Partial<OpeningHours[DayKey]>) {
    set('hours', { ...values.hours, [day]: { ...values.hours[day], ...patch } })
  }

  function discard() {
    setValues(saved)
    setMessage('')
    setError('')
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const submitted = values
    setAction('form')
    setMessage('')
    setError('')
    try {
      await api.saveBusiness({
        name: submitted.name.trim(),
        phone: submitted.phone.trim() || null,
        address: submitted.address.trim() || null,
        currency: submitted.currency.trim().toUpperCase(),
        service_mode: submitted.serviceMode,
        service_charge_rate: submitted.serviceChargeRate,
        tax_rate: submitted.taxRate,
        brand_color: submitted.brandColor,
        timezone: submitted.timezone.trim(),
        opening_hours: Object.fromEntries(dayKeys.map((day) => [day, submitted.hours[day].closed ? { closed: true, open: null, close: null } : submitted.hours[day]])) as OpeningHours,
        halal_status: submitted.halalStatus,
        halal_note: submitted.halalNote.trim() || null,
        about: submitted.about.trim() || null,
      })
      await onChanged()
      setSaved(submitted)
      setMessage('Business details saved.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not save business details.')
    } finally {
      setAction(null)
    }
  }

  async function uploadLogo() {
    if (!logoFile) return
    setAction('logo')
    setError('')
    setMessage('')
    try {
      await api.uploadLogo(logoFile)
      window.dispatchEvent(new Event('business-logo-changed'))
      await onChanged()
      setLogoVersion(Date.now())
      setLogoFile(null)
      setMessage('Company logo saved.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not upload company logo.')
    } finally { setAction(null) }
  }

  async function removeLogo() {
    setAction('logo')
    setError('')
    setMessage('')
    try {
      await api.removeLogo()
      window.dispatchEvent(new Event('business-logo-changed'))
      await onChanged()
      setMessage('Company logo removed.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not remove company logo.')
    } finally { setAction(null) }
  }

  async function uploadQr() {
    if (!qrFile) return
    setAction('qr')
    setError('')
    setMessage('')
    try {
      await api.uploadPaymentQr(qrFile)
      await onChanged()
      setQrVersion(Date.now())
      setQrFile(null)
      setMessage('Payment QR image saved.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not upload payment QR image.')
    } finally { setAction(null) }
  }

  async function removeQr() {
    setAction('qr')
    setError('')
    try {
      await api.removePaymentQr()
      await onChanged()
      setMessage('Payment QR image removed.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not remove payment QR image.')
    } finally { setAction(null) }
  }

  const serviceRate = asRate(values.serviceChargeRate)
  const taxRate = asRate(values.taxRate)
  const serviceCents = Math.round(10000 * serviceRate / 100)
  const taxCents = Math.round((10000 + serviceCents) * taxRate / 100)
  const money = (cents: number) => (cents / 100).toFixed(2)
  const currencyCode = values.currency.trim().toUpperCase() || 'MYR'
  const brandText = foreground(values.brandColor)
  const logoSrc = profile?.has_logo ? `/api/v1/business/logo?v=${logoVersion}` : null
  const qrSrc = profile?.has_payment_qr ? `/api/v1/business/payment-qr?v=${qrVersion}` : null
  const lockedNote = (what: string) => profile ? null : `Save your business details before uploading ${what}.`

  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-6">
      <header>
        <p className="text-[13px] text-fg-muted">Workspace settings</p>
        <h1 className={pageTitle}>Business details</h1>
        <p className={pageLead}>Set the identity and rules used across your restaurant workspace.</p>
      </header>

      <p className="sr-only" role="status">{message}</p>

      <form className="grid w-full max-w-3xl gap-6" onSubmit={(event) => void handleSubmit(event)}>
        {!profile && <AlertBanner variant="info" title="Let’s set up your restaurant">Fill in the basics and save. You can add a logo and a payment QR right after.</AlertBanner>}

        <Section id="basics" icon={<Store />} title="Basics" description="Who you are and how guests can order.">
          <Input label="Business name" value={values.name} onValueChange={(next) => set('name', next)} maxLength={255} required placeholder="Your café or restaurant" hint="Shown in the sidebar, on receipts and to customers." />
          <div className="grid gap-5 sm:grid-cols-2">
            <Input label="Phone number" type="tel" value={values.phone} onValueChange={(next) => set('phone', next)} maxLength={50} placeholder="Optional" hint="Printed on receipts." />
            <Input label="Currency code" value={values.currency} onValueChange={(next) => set('currency', next)} maxLength={3} minLength={3} required placeholder="MYR" hint="Three letters, like MYR or SGD." />
          </div>
          <Textarea label="Address" value={values.address} onValueChange={(next) => set('address', next)} minRows={3} maxLength={2000} placeholder="Optional business address" />
          <RadioGroup
            label="Order types"
            description="Choose what guests can order."
            layout="cards"
            size="sm"
            value={values.serviceMode}
            onValueChange={(next) => set('serviceMode', next as BusinessProfile['service_mode'])}
            options={serviceModes.map((mode) => ({ value: mode.value, label: <span className="flex items-center gap-2">{mode.icon}{mode.label}</span>, description: mode.description }))}
          />
        </Section>

        <Section id="look" icon={<Palette />} title="Look and feel" description="Your colour and logo, shown in the sidebar and on the customer pages.">
          <div className="grid gap-3 rounded-[20px] bg-subtle p-4" role="group" aria-label="Preview">
            <p className="text-xs font-medium uppercase tracking-wide text-fg-subtle">Preview</p>
            <div className="flex min-w-0 items-center gap-3 rounded-2xl px-3 py-3" style={{ backgroundColor: values.brandColor, color: brandText }}>
              {logoSrc
                ? <img src={logoSrc} alt="" className="size-10 flex-none rounded-xl bg-white object-contain p-1" />
                : <span className="grid size-10 flex-none place-items-center rounded-xl bg-white/20 text-base font-semibold" aria-hidden="true">{(values.name.trim()[0] ?? 'F').toUpperCase()}</span>}
              <span className="min-w-0 truncate text-sm font-semibold">{values.name.trim() || 'Your business name'}</span>
            </div>
            <div className="flex flex-wrap items-center gap-3">
              <span className="inline-flex h-9 items-center rounded-full px-4 text-sm font-medium" style={{ backgroundColor: values.brandColor, color: brandText }} aria-hidden="true">Sample button</span>
              <span className="text-[13px] text-fg-muted">Buttons and highlights use this colour once you save.</span>
            </div>
          </div>

          <div className="grid gap-3">
            <div>
              <label htmlFor="brand-color" className="text-sm font-medium">Brand colour</label>
              <p className="text-[13px] leading-5 text-fg-muted">Pick a colour that is easy to read with white or black text.</p>
            </div>
            <div className="flex flex-wrap items-center gap-3">
              <input
                id="brand-color"
                type="color"
                value={values.brandColor}
                onChange={(event) => set('brandColor', event.target.value)}
                className="size-11 flex-none cursor-pointer rounded-xl border border-border bg-surface p-1 outline-none focus-visible:ring-2 focus-visible:ring-[var(--select)] focus-visible:ring-offset-2 focus-visible:ring-offset-[var(--bg)]"
              />
              <span className="font-mono text-sm tabular-nums text-fg-muted">{values.brandColor.toUpperCase()}</span>
              <div className="flex flex-wrap items-center gap-2" role="group" aria-label="Suggested colours">
                {swatches.map((swatch) => (
                  <button
                    key={swatch}
                    type="button"
                    aria-label={`Use ${swatch.toUpperCase()}`}
                    aria-pressed={values.brandColor.toLowerCase() === swatch}
                    onClick={() => set('brandColor', swatch)}
                    style={{ backgroundColor: swatch }}
                    className="grid size-8 place-items-center rounded-full shadow-[0_0_0_1px_rgb(0_0_0/0.12)] outline-none focus-visible:ring-2 focus-visible:ring-[var(--select)] focus-visible:ring-offset-2 focus-visible:ring-offset-[var(--bg)]"
                  >
                    {values.brandColor.toLowerCase() === swatch && <Check className="size-4" style={{ color: foreground(swatch) }} aria-hidden="true" />}
                  </button>
                ))}
              </div>
            </div>
          </div>

          <ImageUpload
            title="Company logo"
            hint="A square image replaces the F&B mark in the sidebar."
            alt="Current company logo"
            currentSrc={logoSrc}
            file={logoFile}
            onFile={setLogoFile}
            onUpload={() => void uploadLogo()}
            onRemove={() => void removeLogo()}
            uploadLabel="Upload logo"
            removeLabel="Remove logo"
            uploading={action === 'logo'}
            disabled={busy}
            locked={lockedNote('a logo')}
          />
        </Section>

        <Section id="payment" icon={<QrCode />} title="Taking payment" description="Show your own bank or e-wallet QR beside the bill.">
          <ImageUpload
            title="Counter payment QR"
            hint="Upload the official QR image from your bank or payment provider. Staff show it beside the bill and confirm payment in the provider’s app."
            alt="Business payment QR code"
            currentSrc={qrSrc}
            file={qrFile}
            onFile={setQrFile}
            onUpload={() => void uploadQr()}
            onRemove={() => void removeQr()}
            uploadLabel="Upload QR"
            removeLabel="Remove QR"
            uploading={action === 'qr'}
            disabled={busy}
            locked={lockedNote('a payment QR')}
            large
          />
        </Section>

        <Section id="tax" icon={<Percent />} title="Tax and charges" description="Both start at 0%. Set the rates that apply to your business.">
          <div className="grid gap-5 sm:grid-cols-2">
            <Input label="Service charge" type="number" inputMode="decimal" min="0" max="100" step="0.01" suffix="%" value={values.serviceChargeRate} onValueChange={(next) => set('serviceChargeRate', next)} required hint="Added to the bill after any discount." />
            <Input label="Tax" type="number" inputMode="decimal" min="0" max="100" step="0.01" suffix="%" value={values.taxRate} onValueChange={(next) => set('taxRate', next)} required hint="Worked out after the discount and service charge." />
          </div>
          <div className="rounded-[20px] bg-subtle px-4 py-4 text-sm">
            <p className="mb-2 text-xs font-medium uppercase tracking-wide text-fg-subtle">Example on a {currencyCode} 100.00 bill</p>
            <dl className="grid gap-1.5">
            <div className="flex justify-between gap-3"><dt className="text-fg-muted">Subtotal</dt><dd className="tabular-nums">{money(10000)}</dd></div>
            <div className="flex justify-between gap-3"><dt className="text-fg-muted">Service charge ({serviceRate}%)</dt><dd className="tabular-nums">{money(serviceCents)}</dd></div>
            <div className="flex justify-between gap-3"><dt className="text-fg-muted">Tax ({taxRate}%)</dt><dd className="tabular-nums">{money(taxCents)}</dd></div>
            <div className="mt-1 flex justify-between gap-3 border-t border-border pt-2 font-semibold"><dt>Guest pays</dt><dd className="tabular-nums">{currencyCode} {money(10000 + serviceCents + taxCents)}</dd></div>
            </dl>
          </div>
        </Section>

        <Section id="assistant" icon={<MessageCircle />} title="Customer assistant and bookings" description="The chat assistant answers using only these details, your menu and your FAQ. Opening hours also decide which booking times are accepted.">
          <div className="grid min-w-0 gap-1" role="group" aria-labelledby="hours-title">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <h3 id="hours-title" className="text-sm font-medium">Opening hours</h3>
              <Button type="button" size="xs" variant="ghost" onClick={() => set('hours', Object.fromEntries(dayKeys.map((day) => [day, { ...values.hours.mon }])) as OpeningHours)}>Copy Monday to every day</Button>
            </div>
            <ul className="divide-y divide-border">
              {dayKeys.map((day) => {
                const entry = values.hours[day]
                return (
                  <li key={day} className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-2 py-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)]">
                    <Switch size="sm" checked={!entry.closed} onCheckedChange={(open) => setDay(day, { closed: !open, open: entry.open ?? '10:00', close: entry.close ?? '22:00' })} label={dayNames[day]} />
                    {entry.closed
                      ? <span className="justify-self-end text-[13px] text-fg-muted sm:justify-self-start">Closed</span>
                      : <span className="col-span-2 flex items-center gap-2 sm:col-span-1">
                        <Input size="sm" type="time" aria-label={`${dayNames[day]} opens`} value={entry.open ?? ''} required onValueChange={(next) => setDay(day, { open: next })} className="min-w-0 flex-1" />
                        <span className="text-[13px] text-fg-muted" aria-hidden="true">to</span>
                        <Input size="sm" type="time" aria-label={`${dayNames[day]} closes`} value={entry.close ?? ''} required onValueChange={(next) => setDay(day, { close: next })} className="min-w-0 flex-1" />
                      </span>}
                  </li>
                )
              })}
            </ul>
          </div>

          <Input label="Time zone" value={values.timezone} onValueChange={(next) => set('timezone', next)} required maxLength={64} placeholder="Asia/Kuala_Lumpur" hint="Opening hours and booking times follow this zone." />

          <RadioGroup
            label="Halal status"
            description="Customers can ask the assistant about this."
            layout="cards"
            size="sm"
            value={values.halalStatus}
            onValueChange={(next) => set('halalStatus', next as HalalStatus)}
            options={halalOptions}
          />
          <Textarea label="Halal note (optional)" value={values.halalNote} onValueChange={(next) => set('halalNote', next)} minRows={2} maxLength={1000} placeholder="For example: certificate number, or which suppliers are halal certified" />
          <Textarea label="About the restaurant (optional)" value={values.about} onValueChange={(next) => set('about', next)} minRows={3} maxLength={3000} placeholder="A short description the assistant can share with customers" hint="Tell your story in a few lines." />
        </Section>

        <AnimatePresence>
          {showBar && (
            <motion.div
              key="bar"
              initial={reduceMotion ? { opacity: 0 } : { opacity: 0, y: 16 }}
              animate={{ opacity: 1, y: 0 }}
              exit={reduceMotion ? { opacity: 0 } : { opacity: 0, y: 16 }}
              transition={{ duration: 0.18 }}
              className="sticky bottom-[max(12px,env(safe-area-inset-bottom))] z-10 flex min-w-0 flex-wrap items-center gap-x-4 gap-y-3 rounded-[20px] bg-surface px-4 py-3 shadow-[0_0_0_1px_var(--border),0_8px_24px_-8px_rgb(0_0_0/0.18)]"
            >
              {error
                ? <p className="min-w-0 flex-1 basis-56 text-sm leading-5 text-danger-text" role="alert">{error}</p>
                : message && !dirty
                  ? <p className="flex min-w-0 flex-1 basis-56 items-center gap-2 text-sm font-medium text-success-text" aria-hidden="true"><Check className="size-4 flex-none" />{message}</p>
                  : <p className="flex min-w-0 flex-1 basis-56 items-center gap-2 text-sm text-fg-muted"><span className="size-2 flex-none rounded-full bg-warning" aria-hidden="true" />{profile ? 'You have unsaved changes.' : 'Save your details to finish setting up.'}</p>}
              {dirty || busy
                ? <div className="flex flex-none items-center gap-2">
                  {profile && <Button type="button" variant="ghost" disabled={busy || !dirty} onClick={discard}>Discard</Button>}
                  <Button type="submit" loading={action === 'form'} disabled={busy || !dirty}>Save changes</Button>
                </div>
                : <IconButton type="button" variant="ghost" aria-label="Dismiss" onClick={() => { setMessage(''); setError('') }}><X /></IconButton>}
            </motion.div>
          )}
        </AnimatePresence>
      </form>
    </div>
  )
}
