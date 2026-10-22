import { useEffect, useState } from 'react'
import { Button } from '@heroui/react'
import { api, type DashboardSummary, type PaymentMethod, type RevenueSummary } from '../api'

function amount(currency: string, value: string): string {
  return `${currency} ${new Intl.NumberFormat(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(Number(value))}`
}

function methodLabel(method: PaymentMethod | null): string {
  if (method === 'card') return 'Card terminal'
  if (method === 'qr') return 'QR payment'
  if (method === 'e_wallet') return 'E-wallet'
  if (method === 'cash') return 'Cash'
  return 'Other'
}

function CurrencyRevenue({ summary }: { summary: RevenueSummary }) {
  const total = Number(summary.total)

  return <section className="revenue-section" aria-label={`${summary.currency} revenue`}>
    <div className="revenue-hero">
      <div><p className="eyebrow">TOTAL COLLECTED · {summary.currency}</p><strong>{amount(summary.currency, summary.total)}</strong><span>All recorded payments</span></div>
      <span className="revenue-hero-mark" aria-hidden="true">↗</span>
    </div>
    <div className="revenue-stats">
      <div className="revenue-stat"><span>Last 7 days</span><strong>{amount(summary.currency, summary.last_7_days)}</strong><small>Rolling 7-day period</small></div>
      <div className="revenue-stat"><span>Last 30 days</span><strong>{amount(summary.currency, summary.last_30_days)}</strong><small>Rolling 30-day period</small></div>
      <div className="revenue-stat"><span>Paid orders</span><strong>{summary.paid_orders}</strong><small>Included in total collected</small></div>
    </div>
    <div className="panel revenue-methods">
      <div className="panel-heading"><h2>By payment method</h2><small>{summary.currency}</small></div>
      {summary.methods.length === 0
        ? <p className="empty-note">No payments recorded yet. Paid orders will appear here.</p>
        : <div className="revenue-method-list">{summary.methods.map((entry) => <div className="revenue-method" key={entry.method ?? 'other'}>
          <div><strong>{methodLabel(entry.method)}</strong><span>{amount(summary.currency, entry.total)} · {entry.orders} {entry.orders === 1 ? 'order' : 'orders'}</span></div>
          <div className="revenue-track" aria-hidden="true"><span style={{ width: `${total > 0 ? Math.min(100, Number(entry.total) / total * 100) : 0}%` }} /></div>
        </div>)}</div>}
    </div>
  </section>
}

export function Dashboard() {
  const [summary, setSummary] = useState<DashboardSummary | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  async function refresh() {
    setLoading(true)
    setError('')
    try {
      setSummary(await api.dashboard())
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not load the dashboard.')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    let active = true
    void api.dashboard().then((result) => {
      if (active) setSummary(result)
    }).catch((caught) => {
      if (active) setError(caught instanceof Error ? caught.message : 'Could not load the dashboard.')
    }).finally(() => { if (active) setLoading(false) })
    return () => { active = false }
  }, [])

  return <div className="section-stack dashboard-page">
    <div className="section-heading"><div><p className="eyebrow">PAYMENTS</p><h1>Dashboard</h1></div><p>See how much the restaurant has collected from recorded payments.</p></div>
    <div className="dashboard-toolbar"><p>Totals use the final amount on each paid receipt, including discounts, service charge, and tax.</p><Button variant="secondary" isDisabled={loading} onPress={() => void refresh()}>Refresh totals</Button></div>
    {loading && !summary && <div className="panel loading-panel" role="status">Loading revenue…</div>}
    {error && <div className="customer-error" role="alert">{error}</div>}
    {summary?.currencies.map((currency) => <CurrencyRevenue key={currency.currency} summary={currency} />)}
    <p className="dashboard-footnote">Card and QR amounts reflect payments recorded by staff after manual verification. Different currencies are shown separately.</p>
  </div>
}
