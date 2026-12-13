import { useEffect, useRef } from 'react'
import { createPortal } from 'react-dom'
import { Printer } from 'lucide-react'
import { Receipt } from './Receipt'
import type { ReceiptData } from '../receiptData'
import { PaymentForm, type PaymentBill, type PaymentChoice } from './PaymentForm'
import { Sheet } from './Sheet'
import { AlertBanner } from './uistacks/alert-banner'
import { Button } from './uistacks/button'

type Props = {
  title: string
  description?: string
  onClose: () => void
  receipt: ReceiptData
  bill: PaymentBill & { paid_at: string | null }
  /** Changes when a different bill is opened, so the form starts fresh. */
  formKey: string | number
  subject: string
  busy: boolean
  error: string
  success: string
  /** A problem the guest hit paying online, shown above everything. */
  warning?: string
  onPreview: (discount: string) => Promise<void>
  onRecord: (choice: PaymentChoice) => Promise<void>
}

/** The slide-over where a bill is paid or, once paid, shown as a receipt. Used for one order and for a whole table. */
export function CheckoutSheet({ title, description, onClose, receipt, bill, formKey, subject, busy, error, success, warning, onPreview, onRecord }: Props) {
  const paid = bill.paid_at !== null
  const topRef = useRef<HTMLDivElement>(null)
  // After paying, the form turns into a receipt: start at the top so the confirmation is seen.
  useEffect(() => { if (paid) topRef.current?.scrollIntoView({ block: 'nearest' }) }, [paid])

  return <>
    <Sheet open title={title} description={description} onClose={onClose} focusField={false}>
      <div ref={topRef} className="grid gap-6">
        {warning && <AlertBanner variant="warning" title="Online payment needs a look">{warning}</AlertBanner>}
        {success && <AlertBanner variant="success" title="Payment recorded">{success}</AlertBanner>}
        {!paid && <PaymentForm key={formKey} bill={bill} subject={subject} busy={busy} error={error} onPreview={onPreview} onRecord={onRecord} />}
        {!paid
          ? <section className="grid gap-3" aria-label="Bill details">
            <h3 className="text-sm font-medium">Bill details</h3>
            <Receipt data={receipt} />
          </section>
          : <>
            {error && <AlertBanner variant="danger" title="Something went wrong">{error}</AlertBanner>}
            <Receipt data={receipt} />
            <div className="grid gap-2 sm:grid-cols-2">
              <Button size="lg" leadingIcon={<Printer />} onClick={() => window.print()}>Save as PDF</Button>
              <Button size="lg" variant="secondary" onClick={onClose}>Done</Button>
            </div>
          </>}
      </div>
    </Sheet>
    {paid && createPortal(<div className="receipt-print"><Receipt data={receipt} /></div>, document.body)}
  </>
}
