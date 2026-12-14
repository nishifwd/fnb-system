import { useCallback, useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { Banknote, CreditCard, QrCode } from 'lucide-react'
import type { StaffPaymentMethod } from '../api'
import { Button } from './uistacks/button'
import { FilterChips } from './uistacks/filter-chips'
import { Input } from './uistacks/input'
import { RadioGroup } from './uistacks/radio-group'
import { Switch } from './uistacks/switch'

export type PaymentBill = {
  currency: string
  subtotal: string
  discount_amount: string
  grand_total: string
  payment_qr_available: boolean
}

export type PaymentChoice = { method: StaffPaymentMethod, discount: string, reference: string | null }

type Props = {
  bill: PaymentBill
  /** Names what is being paid in the confirmation, e.g. "order #12" or "Table 4". */
  subject: string
  busy: boolean
  error: string
  /** Asks the server for the total with this discount. Must reject when it fails. */
  onPreview: (discount: string) => Promise<void>
  onRecord: (choice: PaymentChoice) => Promise<void>
}

const methods = {
  cash: { name: 'Cash', short: 'Cash', icon: <Banknote className="size-4 text-fg-muted" aria-hidden="true" />, hint: 'Take cash at the counter' },
  card: { name: 'Card terminal', short: 'Card', icon: <CreditCard className="size-4 text-fg-muted" aria-hidden="true" />, hint: 'Charge it on the card machine' },
  qr: { name: 'QR payment', short: 'QR', icon: <QrCode className="size-4 text-fg-muted" aria-hidden="true" />, hint: 'The customer scans your shop QR' },
} as const satisfies Record<StaffPaymentMethod, { name: string, short: string, icon: ReactNode, hint: string }>

const presets = [{ value: '0', label: 'No discount', percent: 0 }, { value: '5', label: '5% off', percent: 5 }, { value: '10', label: '10% off', percent: 10 }]

const cents = (value: string) => Math.round(Number(value) * 100)

/**
 * Everything staff need to take one payment: discount, how the guest pays, and one big button that says
 * the amount. The discount is applied to the bill by the server a moment after it stops changing, and the
 * button stays off until the total on screen matches the discount in the box.
 */
export function PaymentForm({ bill, subject, busy, error, onPreview, onRecord }: Props) {
  const [discount, setDiscount] = useState(bill.discount_amount)
  const [method, setMethod] = useState<StaffPaymentMethod>('cash')
  const [reference, setReference] = useState('')
  // Checked-the-payment applies to one total only; a different total means the guest has to be checked again.
  const [verifiedTotal, setVerifiedTotal] = useState<string | null>(null)
  const verified = verifiedTotal === bill.grand_total
  const [received, setReceived] = useState('')
  const [pending, setPending] = useState(false)

  const subtotal = Number(bill.subtotal)
  const appliedCents = cents(bill.discount_amount)
  const typedCents = cents(discount)
  const discountError = discount.trim() === '' || !Number.isFinite(Number(discount)) || Number(discount) < 0
    ? 'Enter 0 or more.'
    : Number(discount) > subtotal ? `It can be at most ${bill.currency} ${bill.subtotal}.` : ''
  const inSync = !discountError && typedCents === appliedCents

  const previewRef = useRef(onPreview)
  useEffect(() => { previewRef.current = onPreview }, [onPreview])
  /** The last discount we asked the server about, so typing "5" and getting "5.00" back does not ask again. */
  const asked = useRef(appliedCents)

  const preview = useCallback(async (value: string) => {
    setPending(true)
    try { await previewRef.current(value) }
    catch { asked.current = appliedCents }
    finally { setPending(false) }
  }, [appliedCents])

  useEffect(() => { asked.current = appliedCents }, [appliedCents])

  useEffect(() => {
    if (discountError || typedCents === asked.current) return
    const timer = window.setTimeout(() => { asked.current = typedCents; void preview(discount) }, 500)
    return () => window.clearTimeout(timer)
  }, [discount, discountError, typedCents, preview])

  function choosePreset(percent: number) {
    const next = (subtotal * percent / 100).toFixed(2)
    setDiscount(next)
    asked.current = cents(next)
    void preview(next)
  }

  const needsCheck = method !== 'cash'
  const ready = inSync && !pending && !busy && (!needsCheck || verified)
  const activePreset = presets.find((preset) => cents((subtotal * preset.percent / 100).toFixed(2)) === typedCents && !discountError)

  const receivedAmount = Number(received)
  const change = received.trim() !== '' && Number.isFinite(receivedAmount) ? receivedAmount - Number(bill.grand_total) : null

  let hint = ''
  if (discountError) hint = 'Fix the discount to continue.'
  else if (!inSync) hint = 'Updating the total…'
  else if (needsCheck && !verified) hint = 'Switch on “I checked the payment” to continue.'

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!ready) return
    if (!window.confirm(`Record ${bill.currency} ${bill.grand_total} by ${methods[method].name} for ${subject}?`)) return
    await onRecord({ method, discount, reference: needsCheck ? reference.trim() || null : null })
  }

  return <form className="grid gap-6" onSubmit={(event) => void submit(event)} noValidate>
    <div className="rounded-[20px] bg-select-soft px-4 py-5 text-center">
      <div className="text-sm font-medium text-fg-muted">Amount to collect</div>
      <div className="mt-1 text-[36px] font-semibold leading-tight tracking-[-0.02em] tabular-nums" aria-live="polite">{bill.currency} {bill.grand_total}</div>
      <div className="mt-1 h-5 text-[13px] text-fg-muted">{pending || (!inSync && !discountError) ? 'Updating the total…' : Number(bill.discount_amount) > 0 ? `Includes ${bill.currency} ${bill.discount_amount} discount` : 'No discount applied'}</div>
    </div>

    <section className="grid gap-3" aria-label="Discount">
      <h3 className="text-sm font-medium">Any discount?</h3>
      <FilterChips
        aria-label="Quick discount"
        multiple={false}
        all={false}
        clearLabel={false}
        size="md"
        options={presets.map(({ value, label }) => ({ value, label }))}
        value={activePreset ? [activePreset.value] : []}
        onValueChange={(next) => { const chosen = presets.find((preset) => preset.value === next[0]); if (chosen) choosePreset(chosen.percent) }}
      />
      <Input
        label="Or type an amount"
        prefix={bill.currency}
        type="number"
        inputMode="decimal"
        min="0"
        max={bill.subtotal}
        step="0.01"
        value={discount}
        onValueChange={setDiscount}
        error={discountError || undefined}
      />
    </section>

    <RadioGroup
      label="How is the guest paying?"
      size="sm"
      layout="cards"
      value={method}
      onValueChange={(next) => { setMethod(next as StaffPaymentMethod); setVerifiedTotal(null) }}
      options={(Object.keys(methods) as StaffPaymentMethod[]).map((key) => ({
        value: key,
        label: <span className="flex items-center gap-2">{methods[key].icon}{methods[key].name}</span>,
        description: methods[key].hint,
      }))}
    />

    {method === 'cash' && <Input
      label="Cash received (optional)"
      prefix={bill.currency}
      type="number"
      inputMode="decimal"
      min="0"
      step="0.01"
      value={received}
      onValueChange={setReceived}
      validation={change === null ? 'none' : change < 0 ? 'error' : 'success'}
      hint={change === null ? 'Type what the guest hands you to see the change.' : undefined}
      error={change !== null && change < 0 ? `${bill.currency} ${Math.abs(change).toFixed(2)} short.` : undefined}
    />}
    {method === 'cash' && change !== null && change >= 0 && <p className="-mt-3 rounded-2xl bg-success-soft px-4 py-3 text-sm font-medium text-success-text" role="status">Give back {bill.currency} {change.toFixed(2)}</p>}

    {needsCheck && <section className="grid gap-4 rounded-[20px] bg-subtle p-4" aria-label="Check the payment">
      {method === 'qr' && (bill.payment_qr_available
        ? <img className="mx-auto size-48 rounded-2xl border border-border bg-white object-contain p-2" src="/api/v1/business/payment-qr" alt="Scan this business payment QR" />
        : <p className="text-[13px] leading-5 text-fg-muted">Use your bank’s QR standee. An owner can upload it in Business settings to show it here.</p>)}
      <p className="text-sm leading-5"><strong className="font-medium">Ask the guest to pay {bill.currency} {bill.grand_total}.</strong> <span className="text-fg-muted">{method === 'card' ? 'Wait for the terminal to say approved.' : 'Look for the payment in your bank app.'}</span></p>
      <Input label="Reference (optional)" value={reference} onValueChange={setReference} maxLength={100} placeholder="From the terminal or bank app" />
      <Switch checked={verified} onCheckedChange={(on) => setVerifiedTotal(on ? bill.grand_total : null)} label="I checked the payment" description="Only switch on once you can see it went through." />
    </section>}

    <div className="sticky bottom-0 z-10 -mx-5 -mb-5 grid gap-2 border-t border-border bg-surface px-5 pb-[max(12px,env(safe-area-inset-bottom))] pt-3 sm:-mx-6 sm:px-6">
      {error && <p className="text-[13px] leading-5 text-danger-text" role="alert">{error}</p>}
      <Button type="submit" size="xl" className="w-full" loading={busy} disabled={!ready}>Record {bill.currency} {bill.grand_total} · {methods[method].short}</Button>
      {hint && <p className="text-center text-xs text-fg-muted">{hint}</p>}
    </div>
  </form>
}
