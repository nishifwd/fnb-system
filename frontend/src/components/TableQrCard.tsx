import { useEffect, useState } from 'react'
import { createPortal } from 'react-dom'
import { Copy, Download, Printer, RefreshCw } from 'lucide-react'
import QRCode from 'qrcode'
import { api, type DiningTable, tableName } from '../api'
import { Sheet } from './Sheet'
import { AlertBanner } from './uistacks/alert-banner'
import { Button } from './uistacks/button'
import { Input } from './uistacks/input'
import { Skeleton } from './uistacks/skeleton'
import { Switch } from './uistacks/switch'

type Props = { table: DiningTable, onChanged: () => Promise<void>, onClose: () => void, open?: boolean }

export function TableQrCard({ table, onChanged, onClose, open = true }: Props) {
  const [baseUrl, setBaseUrl] = useState(() => localStorage.getItem('fnb-customer-base-url') ?? window.location.origin)
  const [qrResult, setQrResult] = useState<{ url: string, image: string } | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  let url = ''
  try {
    const origin = new URL(baseUrl)
    if (!['http:', 'https:'].includes(origin.protocol)) throw new Error('Unsupported URL')
    url = `${origin.origin}/order/${table.qr_token}`
  } catch { /* Show the URL error below. */ }
  const computerOnlyUrl = url && ['localhost', '127.0.0.1', '[::1]'].includes(new URL(url).hostname)
  const qrImage = qrResult?.url === url ? qrResult.image : ''

  useEffect(() => {
    let active = true
    if (url) void QRCode.toDataURL(url, { width: 320, margin: 2, errorCorrectionLevel: 'M' })
      .then((image) => { if (active) setQrResult({ url, image }) })
      .catch(() => { if (active) setError('Could not generate this QR code.') })
    return () => { active = false }
  }, [url])

  async function changeEnabled() {
    setBusy(true)
    setError('')
    try {
      await api.setTableQrEnabled(table.id, !table.qr_enabled)
      await onChanged()
      setMessage(table.qr_enabled ? 'Customer ordering paused for this table.' : 'Customer ordering enabled.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not update customer ordering.')
    } finally { setBusy(false) }
  }

  async function rotate() {
    if (!window.confirm(`Replace the QR link for ${table.label}? The old printed QR will stop working.`)) return
    setBusy(true)
    setError('')
    try {
      await api.rotateTableQr(table.id)
      await onChanged()
      setMessage('QR link replaced. Print the new code for this table.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not replace the QR link.')
    } finally { setBusy(false) }
  }

  async function copyLink() {
    setError('')
    try {
      await navigator.clipboard.writeText(url)
      setMessage('Customer link copied.')
    } catch {
      setError('Could not copy the link. Select the link below the code to copy it.')
    }
  }

  function download() {
    const link = document.createElement('a')
    link.href = qrImage
    link.download = `${table.label.replace(/[^\w-]+/g, '-').replace(/^-+|-+$/g, '') || 'table'}-qr.png`
    link.click()
  }

  return <>
    <Sheet
      open={open}
      title={`Customer QR · ${table.label}`}
      description={`Print this code and place it on ${tableName(table.label)}. Anyone with the link can send orders for it.`}
      onClose={onClose}
      focusField={false}
    >
      <div className="grid gap-5">
        {error && <AlertBanner key={error} variant="danger" title={error} />}
        {message && !error && <AlertBanner key={message} variant="success" title={message} dismissible onOpenChange={(visible) => { if (!visible) setMessage('') }} />}
        {computerOnlyUrl && <AlertBanner variant="warning" title="This QR only works on this computer">Enter a LAN or HTTPS address that customers' phones can reach before printing it.</AlertBanner>}
        {!table.qr_enabled && <AlertBanner variant="warning" title="Customer ordering is paused">This QR will not open the menu until you turn ordering back on.</AlertBanner>}

        <section aria-label="QR code preview" className="grid justify-items-center gap-3 rounded-[20px] bg-subtle p-5">
          {url ? <>
            <div className="grid aspect-square w-full max-w-[248px] place-items-center rounded-[16px] bg-white p-3 shadow-[var(--shadow-card)]">
              {qrImage
                ? <img src={qrImage} alt={`QR code for ${tableName(table.label)}`} className="size-full" />
                : <Skeleton shape="block" width="100%" height="100%" radius={8} />}
            </div>
            <div className="min-w-0 max-w-full text-center">
              <p className="text-lg font-semibold leading-6 tracking-[-0.01em]">{table.label}</p>
              <p className="text-[13px] text-fg-muted">Scan to order at your table</p>
              <a href={url} target="_blank" rel="noreferrer" className="mt-1 block break-all rounded text-xs text-select-text underline-offset-2 outline-none hover:underline focus-visible:ring-2 focus-visible:ring-[var(--select)]">{url}</a>
            </div>
          </> : <p className="py-6 text-center text-sm text-danger-text">Enter a valid http or https site URL below.</p>}
        </section>

        <div className="grid grid-cols-1 gap-2 min-[420px]:grid-cols-3">
          <Button leadingIcon={<Printer />} disabled={!qrImage || busy} onClick={() => window.print()}>Print</Button>
          <Button variant="outline" leadingIcon={<Copy />} disabled={!url || busy} onClick={() => void copyLink()}>Copy link</Button>
          <Button variant="outline" leadingIcon={<Download />} disabled={!qrImage || busy} onClick={download}>Download</Button>
        </div>

        <Switch
          side="left"
          label="Customers can order from this QR"
          description={table.qr_enabled ? 'Turn off to pause ordering for this table.' : 'Paused. Turn on to let customers order again.'}
          checked={table.qr_enabled}
          disabled={busy}
          onCheckedChange={() => void changeEnabled()}
        />

        <Input
          label="Customer-facing site URL"
          type="url"
          inputMode="url"
          value={baseUrl}
          onValueChange={(value) => { setBaseUrl(value); localStorage.setItem('fnb-customer-base-url', value) }}
          placeholder="https://your-restaurant.example"
          hint="The address customers' phones open. Saved on this device."
          error={url ? undefined : 'Enter a valid http or https site URL.'}
        />

        <div className="grid gap-2 border-t border-border pt-5">
          <p className="text-[13px] leading-5 text-fg-muted">Lost or shared a printed code? Replace the link. The old printed QR stops working.</p>
          <Button variant="outline" size="sm" className="w-fit text-danger-text" leadingIcon={<RefreshCw />} disabled={busy} onClick={() => void rotate()}>Replace QR link</Button>
        </div>
      </div>
    </Sheet>
    {open && qrImage && createPortal(<div className="table-qr-print"><h1>{table.label}</h1><p>Scan to order at your table</p><img src={qrImage} alt="" /><small>{url}</small></div>, document.body)}
  </>
}
