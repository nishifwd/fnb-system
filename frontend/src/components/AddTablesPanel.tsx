import { useState, type FormEvent } from 'react'
import { api, type DiningTable } from '../api'
import { previewBatchLabels } from '../tables'
import { Sheet } from './Sheet'
import { AlertBanner } from './uistacks/alert-banner'
import { Button } from './uistacks/button'
import { Input } from './uistacks/input'

type Props = {
  open: boolean
  existingLabels: string[]
  onClose: () => void
  onAdded: (tables: DiningTable[]) => Promise<void>
}

/** Add several tables at once. They need no area or position, so they are ready for orders and QR codes straight away. */
export function AddTablesPanel({ open, existingLabels, onClose, onAdded }: Props) {
  const [count, setCount] = useState('8')
  const [prefix, setPrefix] = useState('Table')
  const [capacity, setCapacity] = useState('4')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const howMany = Math.min(50, Math.max(0, Math.floor(Number(count)) || 0))
  const labels = howMany > 0 ? previewBatchLabels(existingLabels, prefix, howMany) : []

  function close() {
    if (busy) return
    setError('')
    onClose()
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setError('')
    try {
      const created = await api.createTables({ count: howMany, prefix: prefix.trim(), capacity: Number(capacity) })
      await onAdded(created)
      onClose()
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not add tables.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Sheet
      open={open}
      title="Add tables"
      description="They are ready for orders and QR codes straight away. You can place them on the floor plan later."
      onClose={close}
      footer={<>
        <Button type="button" variant="ghost" disabled={busy} onClick={close}>Cancel</Button>
        <Button type="submit" form="add-tables-form" loading={busy} disabled={howMany < 1}>{howMany === 1 ? 'Add 1 table' : `Add ${howMany || ''} tables`}</Button>
      </>}
    >
      {error && <AlertBanner variant="danger" title="Could not add tables" className="mb-4">{error}</AlertBanner>}
      <form id="add-tables-form" className="grid gap-5" onSubmit={(event) => void submit(event)}>
        <Input label="How many tables?" type="number" inputMode="numeric" min="1" max="50" value={count} onValueChange={setCount} required hint="Up to 50 at a time." />
        <div className="grid gap-5 sm:grid-cols-2">
          <Input label="Name" value={prefix} onValueChange={setPrefix} maxLength={40} placeholder="Table" hint="Numbers follow, such as Table 1." />
          <Input label="Seats per table" type="number" inputMode="numeric" min="1" max="20" value={capacity} onValueChange={setCapacity} required />
        </div>
        {labels.length > 0 && (
          <div className="rounded-[16px] bg-subtle p-4">
            <p className="text-sm font-medium">{labels.length === 1 ? 'This will create' : `This will create ${labels.length} tables`}</p>
            <p className="mt-1 text-[13px] leading-5 text-fg-muted">{labels.length <= 6 ? labels.join(', ') : `${labels.slice(0, 3).join(', ')} … ${labels[labels.length - 1]}`}</p>
          </div>
        )}
      </form>
    </Sheet>
  )
}
