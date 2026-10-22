import { useEffect, useState } from 'react'
import { createPortal } from 'react-dom'
import { Button } from '@heroui/react'
import QRCode from 'qrcode'
import { api, type DiningTable } from '../api'

type Props = { table: DiningTable, onChanged: () => Promise<void>, onClose: () => void }

export function TableQrCard({ table, onChanged, onClose }: Props) {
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
    try {
      await navigator.clipboard.writeText(url)
      setMessage('Customer link copied.')
    } catch {
      setError('Could not copy the link. Select the link below to copy it.')
    }
  }

  return <section className="table-qr-card" aria-label={`Customer QR for ${table.label}`}>
    <div className="panel-heading"><h3>Customer QR · {table.label}</h3><button type="button" className="text-button" onClick={onClose}>Close</button></div>
    <p>Print this code and place it on the matching table. Anyone with this link can send orders for {table.label}.</p>
    <label className="field">Customer-facing site URL<input value={baseUrl} onChange={(event) => { setBaseUrl(event.target.value); localStorage.setItem('fnb-customer-base-url', event.target.value) }} placeholder="https://your-restaurant.example" /></label>
    {!url && <p className="error-message">Enter a valid http or https site URL.</p>}
    {computerOnlyUrl && <p className="notice error-message">This QR points to this computer only. Enter a LAN or HTTPS address that customers' phones can reach before printing it.</p>}
    {url && <div className="table-qr-preview">
      {qrImage && <img src={qrImage} alt={`QR code for table ${table.label}`} />}
      <a href={url} target="_blank" rel="noreferrer">{url}</a>
    </div>}
    {error && <p className="error-message" role="alert">{error}</p>}
    {message && <p className="success-message" role="status">{message}</p>}
    <div className="table-qr-actions">
      <Button variant="secondary" isDisabled={!url || busy} onPress={() => void copyLink()}>Copy link</Button>
      <Button variant="secondary" isDisabled={!qrImage || busy} onPress={() => window.print()}>Print QR</Button>
      <Button variant="secondary" isDisabled={busy} onPress={() => void changeEnabled()}>{table.qr_enabled ? 'Pause ordering' : 'Enable ordering'}</Button>
      <Button variant="secondary" isDisabled={busy} onPress={() => void rotate()}>Replace link</Button>
    </div>
    {!table.qr_enabled && <p>Customer ordering is paused. This QR will not open the menu until it is enabled.</p>}
    {qrImage && createPortal(<div className="table-qr-print"><h1>{table.label}</h1><p>Scan to order at your table</p><img src={qrImage} alt="" /><small>{url}</small></div>, document.body)}
  </section>
}
