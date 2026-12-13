import { useEffect, useState } from 'react'
import { RefreshCw } from 'lucide-react'
import { api, type DashboardSummary, type PaymentMethod, type RevenueSummary } from '../api'
import { AlertBanner } from './uistacks/alert-banner'
import { Button } from './uistacks/button'
import { DonutChart } from './uistacks/donut-chart'
import { EmptyState } from './uistacks/empty-state'
import { Skeleton } from './uistacks/skeleton'
import { StatCard } from './uistacks/stat-card'
import { card, pageLead, pageTitle } from './ui'

function amount(currency: string, value: string | number): string {
  return `${currency} ${new Intl.NumberFormat(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(Number(value))}`
}

function methodLabel(method: PaymentMethod | null): string {
  if (method === 'card') return 'Card terminal'
  if (method === 'qr') return 'QR payment'
  if (method === 'e_wallet') return 'E-wallet'
  if (method === 'online') return 'Paid online'
  if (method === 'cash') return 'Cash'
  return 'Other'
}

function CurrencyRevenue({ summary }: { summary: RevenueSummary }) {
  const money = (value: number) => amount(summary.currency, value)
  const plain = (value: number) => new Intl.NumberFormat(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(value)
  const slices = summary.methods
    .filter((entry) => Number(entry.total) > 0)
    .map((entry) => ({ label: `${methodLabel(entry.method)} · ${entry.orders} ${entry.orders === 1 ? 'order' : 'orders'}`, value: Number(entry.total) }))

  return <section className="grid gap-4" aria-label={`${summary.currency} revenue`}>
    <h2 className="text-base font-semibold tracking-[-0.01em]">{summary.currency}</h2>
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <StatCard label="Total collected" value={Number(summary.total)} format={money} comparison="All recorded payments" />
      <StatCard label="Last 7 days" value={Number(summary.last_7_days)} format={money} comparison="Rolling 7-day period" />
      <StatCard label="Last 30 days" value={Number(summary.last_30_days)} format={money} comparison="Rolling 30-day period" />
      <StatCard label="Paid orders" value={summary.paid_orders} comparison="Included in total collected" />
    </div>
    {slices.length === 0
      ? <div className={`${card} p-6`}><h3 className="text-base font-semibold tracking-[-0.01em]">By payment method</h3><EmptyState className="mt-2" size="sm" variant="first-use" title="No payments recorded yet" description="Paid orders will appear here." /></div>
      : <DonutChart title="By payment method" slices={slices} totalLabel={`Collected · ${summary.currency}`} format={plain} />}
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

  return <div className="grid grid-cols-[minmax(0,1fr)] gap-6">
    <header className="flex flex-wrap items-end justify-between gap-4">
      <div><p className="text-[13px] text-fg-muted">Payments</p><h1 className={pageTitle}>Dashboard</h1><p className={pageLead}>See how much the restaurant has collected from recorded payments.</p></div>
      <Button variant="secondary" leadingIcon={<RefreshCw />} loading={loading} onClick={() => void refresh()}>Refresh totals</Button>
    </header>
    <p className="-mt-2 text-[13px] leading-5 text-fg-muted">Totals use the final amount on each paid receipt, including discounts, service charge, and tax.</p>
    {loading && !summary && <div className="grid gap-4" role="status" aria-label="Loading revenue">
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">{[0, 1, 2, 3].map((index) => <Skeleton key={index} shape="block" height={118} radius={20} />)}</div>
      <Skeleton shape="block" height={240} radius={20} />
    </div>}
    {error && <AlertBanner variant="danger" title="Could not load the dashboard">{error}</AlertBanner>}
    {summary?.currencies.map((currency) => <CurrencyRevenue key={currency.currency} summary={currency} />)}
    <p className="text-xs leading-5 text-fg-subtle">Card and QR amounts reflect payments recorded by staff after manual verification. Different currencies are shown separately.</p>
  </div>
}
