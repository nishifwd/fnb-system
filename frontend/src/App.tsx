import { lazy, Suspense, useEffect, useState } from 'react'
import { ArrowUpRight, KeyRound, CalendarClock, ChartNoAxesColumn, ChefHat, ClipboardList, ExternalLink, LayoutGrid, LogOut, MessageCircleQuestion, ReceiptText, Store, UtensilsCrossed, Armchair, Users, BriefcaseBusiness, CalendarDays, Palmtree } from 'lucide-react'
import type { ReactNode } from 'react'
import { Avatar } from './components/uistacks/avatar'
import { Badge } from './components/uistacks/badge'
import { Button } from './components/uistacks/button'
import { EmptyState } from './components/uistacks/empty-state'
import { AlertBanner } from './components/uistacks/alert-banner'
import { StatCard } from './components/uistacks/stat-card'
import { StatusIcon } from './components/uistacks/status-icon'
import { card, pageLead, pageTitle } from './components/ui'
import { api, ApiError, type Branding, type BusinessProfile, type DiningTable, type FloorArea, type FloorLayout, type MenuCategory, type MenuItem, type StaffUser } from './api'
import { ChangePasswordSheet } from './components/ChangePasswordSheet'
import { LoginScreen } from './components/LoginScreen'
import { brandStyle } from './brand'

// Each staff screen is fetched the first time it is opened, so the app starts faster on a phone.
const BusinessSettings = lazy(() => import('./components/BusinessSettings').then((module) => ({ default: module.BusinessSettings })))
const MenuManager = lazy(() => import('./components/MenuManager').then((module) => ({ default: module.MenuManager })))
const TableManager = lazy(() => import('./components/TableManager').then((module) => ({ default: module.TableManager })))
const StaffManager = lazy(() => import('./components/StaffManager').then((module) => ({ default: module.StaffManager })))
const WaiterOrders = lazy(() => import('./components/WaiterOrders').then((module) => ({ default: module.WaiterOrders })))
const KitchenOrders = lazy(() => import('./components/KitchenOrders').then((module) => ({ default: module.KitchenOrders })))
const Billing = lazy(() => import('./components/Billing').then((module) => ({ default: module.Billing })))
const Dashboard = lazy(() => import('./components/Dashboard').then((module) => ({ default: module.Dashboard })))
const BookingsManager = lazy(() => import('./components/BookingsManager').then((module) => ({ default: module.BookingsManager })))
const FaqManager = lazy(() => import('./components/FaqManager').then((module) => ({ default: module.FaqManager })))
const HrPage = lazy(() => import('./components/HrPage').then((module) => ({ default: module.HrPage })))
const MyShifts = lazy(() => import('./components/MyShifts').then((module) => ({ default: module.MyShifts })))
const MyLeave = lazy(() => import('./components/MyLeave').then((module) => ({ default: module.MyLeave })))

type Section = 'overview' | 'dashboard' | 'business' | 'menu' | 'tables' | 'staff' | 'orders' | 'kitchen' | 'billing' | 'bookings' | 'faq' | 'hr' | 'myshifts' | 'myleave'
type Snapshot = {
  business: BusinessProfile | null
  categories: MenuCategory[]
  items: MenuItem[]
  areas: FloorArea[]
  layout: FloorLayout
  tables: DiningTable[]
}

const navigation: { id: Section, label: string, icon: ReactNode }[] = [
  { id: 'overview', label: 'Overview', icon: <LayoutGrid /> },
  { id: 'dashboard', label: 'Dashboard', icon: <ChartNoAxesColumn /> },
  { id: 'business', label: 'Business', icon: <Store /> },
  { id: 'menu', label: 'Menu', icon: <UtensilsCrossed /> },
  { id: 'tables', label: 'Tables', icon: <Armchair /> },
  { id: 'staff', label: 'Staff', icon: <Users /> },
  { id: 'orders', label: 'Orders', icon: <ClipboardList /> },
  { id: 'kitchen', label: 'Kitchen', icon: <ChefHat /> },
  { id: 'billing', label: 'Billing', icon: <ReceiptText /> },
  { id: 'bookings', label: 'Bookings', icon: <CalendarClock /> },
  { id: 'faq', label: 'FAQ', icon: <MessageCircleQuestion /> },
  { id: 'hr', label: 'HR', icon: <BriefcaseBusiness /> },
  { id: 'myshifts', label: 'My shifts', icon: <CalendarDays /> },
  { id: 'myleave', label: 'My leave', icon: <Palmtree /> },
]

async function fetchSnapshot(): Promise<Snapshot> {
  const [, business, categories, items, areas, layout, tables] = await Promise.all([
    api.health(), api.business(), api.categories(), api.items(), api.areas(), api.layout(), api.tables(),
  ])
  return { business, categories, items, areas, layout, tables }
}

function App() {
  const [user, setUser] = useState<StaffUser | null | undefined>(undefined)
  const [section, setSection] = useState<Section>('overview')
  const [snapshot, setSnapshot] = useState<Snapshot | null>(null)
  const [branding, setBranding] = useState<Branding | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [passwordOpen, setPasswordOpen] = useState(false)
  const [notice, setNotice] = useState('')

  async function refresh() {
    try {
      const [workspace, currentBranding] = await Promise.allSettled([fetchSnapshot(), api.branding()])
      if (currentBranding.status === 'fulfilled') setBranding(currentBranding.value)
      if (workspace.status === 'rejected') throw workspace.reason
      setSnapshot(workspace.value)
      setError('')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not load the workspace.')
      throw caught
    }
  }

  useEffect(() => {
    let active = true
    void Promise.all([api.health(), api.csrf()]).then(() => api.me()).then(async (currentUser) => {
      if (!active) return
      const managesWorkspace = currentUser.role === 'owner' || currentUser.role === 'manager'
      setUser(currentUser)
      if (currentUser.role === 'waiter') setSection('orders')
      if (currentUser.role === 'kitchen') setSection('kitchen')
      const [currentBranding, nextSnapshot] = await Promise.allSettled([
        api.branding(),
        managesWorkspace ? fetchSnapshot() : Promise.resolve(null),
      ])
      if (!active) return
      if (currentBranding.status === 'fulfilled') setBranding(currentBranding.value)
      if (nextSnapshot.status === 'fulfilled' && nextSnapshot.value) setSnapshot(nextSnapshot.value)
      if (nextSnapshot.status === 'rejected') setError(nextSnapshot.reason instanceof Error ? nextSnapshot.reason.message : 'Could not load the workspace.')
    }).catch((caught) => {
      if (!active) return
      if (caught instanceof ApiError && caught.status === 401) setUser(null)
      else { setUser(null); setError(caught instanceof Error ? caught.message : 'Could not load the workspace.') }
    }).finally(() => {
      if (active) setLoading(false)
    })
    return () => { active = false }
  }, [])

  async function handleLogin(currentUser: StaffUser) {
    setUser(currentUser)
    setError('')
    setSection(currentUser.role === 'waiter' ? 'orders' : currentUser.role === 'kitchen' ? 'kitchen' : 'overview')
    if (currentUser.role === 'owner' || currentUser.role === 'manager') {
      setLoading(true)
      try { await refresh() } finally { setLoading(false) }
    } else {
      void api.branding().then(setBranding).catch(() => {})
    }
  }

  useEffect(() => {
    if (!user) return
    function updateBranding() { void api.branding().then(setBranding).catch(() => {}) }
    window.addEventListener('focus', updateBranding)
    return () => window.removeEventListener('focus', updateBranding)
  }, [user])

  const brandColor = branding?.brand_color ?? '#173e31'
  useEffect(() => {
    const root = document.documentElement
    const vars = brandStyle(brandColor) as Record<string, string>
    for (const [name, value] of Object.entries(vars)) root.style.setProperty(name, value)
    return () => { for (const name of Object.keys(vars)) root.style.removeProperty(name) }
  }, [brandColor])

  async function handleLogout() {
    try {
      await api.logout()
      setUser(null)
      setSnapshot(null)
      setBranding(null)
      setSection('overview')
      setError('')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not sign out.')
    }
  }

  async function retry() {
    setLoading(true)
    setError('')
    try {
      await refresh()
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not load the workspace.')
    } finally {
      setLoading(false)
    }
  }

  if (user === undefined) return <div className="grid min-h-dvh place-items-center bg-canvas p-4"><p className="rounded-2xl bg-surface px-5 py-4 text-sm text-fg-muted shadow-[var(--shadow-card)]" role="status">Connecting to your workspace…</p></div>
  if (user === null) return <><LoginScreen onLogin={handleLogin} />{error && <div className="fixed inset-x-4 top-4 z-50 mx-auto max-w-md"><AlertBanner variant="danger" title="Could not sign in">{error}</AlertBanner></div>}</>

  const canManage = user.role === 'owner' || user.role === 'manager'
  const visibleNavigation = navigation.filter((item) => {
    if (item.id === 'myshifts' || item.id === 'myleave') return true
    if (item.id === 'staff') return user.role === 'owner'
    if (item.id === 'orders') return user.role !== 'kitchen'
    if (item.id === 'kitchen') return user.role !== 'waiter'
    if (item.id === 'billing') return user.role !== 'kitchen'
    if (item.id === 'bookings') return user.role !== 'kitchen' && snapshot?.business?.service_mode !== 'takeaway'
    if (item.id === 'tables' && snapshot?.business?.service_mode === 'takeaway') return false
    return canManage
  })
  const sectionLabel = navigation.find((item) => item.id === section)?.label ?? ''
  const takeawayOnly = snapshot?.business?.service_mode === 'takeaway'

  return (
    <div className="flex min-h-dvh flex-col bg-canvas text-fg md:flex-row">
      <aside className="z-10 flex w-full flex-none flex-col border-b border-border bg-surface px-4 pt-[max(10px,env(safe-area-inset-top))] md:sticky md:top-0 md:h-dvh md:w-60 md:overflow-y-auto md:border-b-0 md:border-r md:px-3 md:py-5">
        <div className="flex items-center gap-3 pb-2 md:px-2 md:pb-6">
          <div className="grid size-10 flex-none place-items-center overflow-hidden rounded-xl bg-select text-[13px] font-semibold tracking-tight text-[var(--primary-fg)]">
            <img className="size-full object-cover" src={branding?.logo_version ? `/api/v1/business/logo?v=${branding.logo_version}` : '/cafe-logo.png'} alt="" />
          </div>
          <div className="min-w-0">
            <strong className="line-clamp-2 break-words text-[15px] font-semibold leading-5 tracking-[-0.01em]" title={branding?.name ?? 'F&B System'}>{branding?.name ?? 'F&B System'}</strong>
            <small className="hidden text-xs text-fg-muted md:block">Restaurant workspace</small>
          </div>
        </div>
        <nav aria-label="Main navigation" className="flex gap-1 overflow-x-auto overscroll-x-contain pb-2 [scrollbar-width:none] md:grid md:overflow-visible md:pb-0 [&::-webkit-scrollbar]:hidden">
          {visibleNavigation.map((item) => {
            const active = section === item.id
            return (
              <button
                key={item.id}
                type="button"
                aria-current={active ? 'page' : undefined}
                onClick={() => setSection(item.id)}
                className={`flex min-h-11 flex-none items-center gap-2.5 whitespace-nowrap rounded-xl px-3 text-sm font-medium outline-none transition-colors focus-visible:ring-2 focus-visible:ring-[var(--select)] md:min-h-9 md:w-full ${active ? 'bg-select-soft text-select-text' : 'text-fg-muted hover:bg-subtle hover:text-fg'}`}
              >
                <span className="grid size-[18px] flex-none place-items-center [&_svg]:size-[18px] [&_svg]:stroke-[1.6]" aria-hidden="true">{item.icon}</span>
                {item.label}
              </button>
            )
          })}
        </nav>
        <div className="mt-auto hidden gap-1 pt-4 md:grid">
          <a href="/store" target="_blank" rel="noreferrer" className="flex min-h-9 items-center gap-2.5 rounded-xl px-3 text-sm font-medium text-fg-muted outline-none transition-colors hover:bg-subtle hover:text-fg focus-visible:ring-2 focus-visible:ring-[var(--select)]">
            <ExternalLink size={18} strokeWidth={1.6} aria-hidden="true" />View store page
          </a>
          <div className="mt-2 flex items-center gap-2.5 border-t border-border px-2 pt-4">
            <Avatar name={user.name} size="sm" />
            <div className="min-w-0 leading-tight"><p className="truncate text-[13px] font-medium">{user.name}</p><p className="text-xs capitalize text-fg-muted">{user.role}</p></div>
          </div>
        </div>
      </aside>

      <div className="min-w-0 flex-1">
        <header className="flex h-14 items-center justify-between gap-3 border-b border-border bg-surface px-4 md:px-8">
          <span className="truncate text-[13px] text-fg-muted">{sectionLabel}</span>
          <div className="flex items-center gap-2">
            <Badge tone={error ? 'warning' : 'success'} dot>{error ? 'Attention needed' : 'Connected'}</Badge>
            <Button variant="ghost" size="sm" leadingIcon={<KeyRound />} onClick={() => setPasswordOpen(true)}><span className="hidden sm:inline">Password</span><span className="sr-only sm:hidden">Change password</span></Button>
            <Button variant="ghost" size="sm" leadingIcon={<LogOut />} onClick={() => void handleLogout()}>Sign out</Button>
          </div>
        </header>
        <ChangePasswordSheet open={passwordOpen} onClose={() => setPasswordOpen(false)} onDone={setNotice} />
        <main className={`mx-auto w-full max-w-[1440px] px-4 pb-12 pt-6 md:px-8 md:pt-8`}>
          {notice && <AlertBanner key={notice} className="mb-6" variant="success" title={notice} dismissible onOpenChange={(visible) => { if (!visible) setNotice('') }} />}
          {loading && <div className={`${card} p-6 text-sm text-fg-muted`} role="status">Loading your workspace…</div>}
          {!loading && error && !snapshot && (
            <EmptyState variant="error" title="Could not connect to the server" description={error} primaryAction={{ label: 'Try again', onClick: () => void retry() }} />
          )}
          {!loading && error && snapshot && <AlertBanner variant="danger" title="Something needs attention" className="mb-6">{error}</AlertBanner>}
          <Suspense fallback={<div className={`${card} p-6 text-sm text-fg-muted`} role="status">Loading…</div>}>
          {!loading && snapshot && section === 'overview' && (
            <div className="grid grid-cols-[minmax(0,1fr)] gap-6">
              <header className="flex flex-wrap items-end justify-between gap-4">
                <div>
                  <p className="text-[13px] text-fg-muted">Good to see you</p>
                  <h1 className={pageTitle}>{snapshot.business?.name || 'Your restaurant starts here.'}</h1>
                  <p className={pageLead}>Keep your business details and menu ready for the next service.</p>
                </div>
                <Button variant="secondary" onClick={() => setSection('business')}>Business settings</Button>
              </header>

              <div className={`grid grid-cols-2 gap-4 ${takeawayOnly ? 'xl:grid-cols-3' : 'xl:grid-cols-4'}`}>
                <div className="relative">
                  <div className={`${card} h-full p-5`}>
                    <p className="text-[13px] leading-5 text-fg-muted">Business profile</p>
                    <div className="mt-2 flex h-9 items-center"><Badge tone={snapshot.business ? 'success' : 'warning'} size="lg" dot>{snapshot.business ? 'Ready' : 'Set up'}</Badge></div>
                    <p className="mt-0.5 text-[13px] leading-5 text-fg-muted">{snapshot.business ? snapshot.business.currency : 'Add your details'}</p>
                  </div>
                  <OverlayLink label="Open business settings" onClick={() => setSection('business')} />
                </div>
                <div className="relative">
                  <StatCard className="h-full" label="Menu categories" value={snapshot.categories.length} comparison="Manage categories" />
                  <OverlayLink label="Manage menu categories" onClick={() => setSection('menu')} />
                </div>
                <div className="relative">
                  <StatCard className="h-full" label="Menu items" value={snapshot.items.length} comparison="Manage items" />
                  <OverlayLink label="Manage menu items" onClick={() => setSection('menu')} />
                </div>
                {!takeawayOnly && (
                  <div className="relative">
                    <StatCard className="h-full" label="Dining tables" value={snapshot.tables.length} comparison={`${snapshot.areas.length} ${snapshot.areas.length === 1 ? 'area' : 'areas'} · Arrange floor`} />
                    <OverlayLink label="Arrange tables" onClick={() => setSection('tables')} />
                  </div>
                )}
              </div>

              <section className={`${card} p-6`} aria-labelledby="service-flow">
                <h2 id="service-flow" className="text-base font-semibold tracking-[-0.01em]">From order to receipt</h2>
                <p className="mt-1 max-w-2xl text-sm leading-5 text-fg-muted">Set up your business and menu, print customer ordering codes in Tables, follow orders in Kitchen, then record payment in Billing.</p>
                <ul className="mt-4 divide-y divide-border">
                  <SetupRow done={!!snapshot.business} title="Business profile" hint="Your details, opening hours and brand colour" onOpen={() => setSection('business')} />
                  <SetupRow done={snapshot.items.length > 0} title="Menu" hint={`${snapshot.items.length} ${snapshot.items.length === 1 ? 'item' : 'items'} in ${snapshot.categories.length} ${snapshot.categories.length === 1 ? 'category' : 'categories'}`} onOpen={() => setSection('menu')} />
                  {!takeawayOnly && <SetupRow done={snapshot.tables.length > 0} title="Tables and ordering codes" hint={`${snapshot.tables.length} ${snapshot.tables.length === 1 ? 'table' : 'tables'} · ${snapshot.areas.length} ${snapshot.areas.length === 1 ? 'area' : 'areas'}`} onOpen={() => setSection('tables')} />}
                </ul>
                <div className="mt-5 flex flex-wrap gap-2">
                  <Button variant="secondary" leadingIcon={<ChefHat />} onClick={() => setSection('kitchen')}>Open kitchen</Button>
                  <Button variant="secondary" leadingIcon={<ReceiptText />} onClick={() => setSection('billing')}>Open billing</Button>
                </div>
              </section>
            </div>
          )}
          {!loading && snapshot && section === 'business' && <BusinessSettings profile={snapshot.business} onChanged={refresh} />}
          {!loading && canManage && section === 'dashboard' && <Dashboard />}
          {!loading && snapshot && section === 'menu' && <MenuManager categories={snapshot.categories} items={snapshot.items} currency={snapshot.business?.currency ?? 'MYR'} onChanged={refresh} />}
          {!loading && snapshot && section === 'tables' && <TableManager areas={snapshot.areas} layout={snapshot.layout} tables={snapshot.tables} onChanged={refresh} />}
          {!loading && user.role === 'owner' && section === 'staff' && <StaffManager />}
          {!loading && section === 'orders' && <WaiterOrders />}
          {!loading && section === 'kitchen' && <KitchenOrders />}
          {!loading && section === 'billing' && <Billing />}
          {!loading && user.role !== 'kitchen' && section === 'bookings' && <BookingsManager />}
          {!loading && canManage && section === 'faq' && <FaqManager />}
          {!loading && section === 'myshifts' && <MyShifts />}
          {!loading && section === 'myleave' && <MyLeave />}
          {!loading && canManage && section === 'hr' && <HrPage isOwner={user.role === 'owner'} currency={snapshot?.business?.currency ?? 'MYR'} />}
          </Suspense>
        </main>
      </div>
    </div>
  )
}

/** Invisible button laid over a card so the whole card navigates, without nesting block content in a button. */
function OverlayLink({ label, onClick }: { label: string, onClick: () => void }) {
  return <button type="button" aria-label={label} onClick={onClick} className="absolute inset-0 rounded-[20px] outline-none transition-shadow hover:shadow-[0_0_0_1.5px_var(--select)] focus-visible:shadow-[0_0_0_2px_var(--select)]" />
}

function SetupRow({ done, title, hint, onOpen }: { done: boolean, title: string, hint: string, onOpen: () => void }) {
  return (
    <li>
      <button type="button" onClick={onOpen} className="group flex w-full items-center gap-3 rounded-xl px-1 py-3 text-left outline-none focus-visible:ring-2 focus-visible:ring-[var(--select)]">
        <StatusIcon status={done ? 'done' : 'todo'} label={done ? 'Done' : 'To do'} />
        <span className="min-w-0 flex-1"><span className="block text-sm font-medium">{title}</span><span className="block truncate text-[13px] text-fg-muted">{hint}</span></span>
        <ArrowUpRight size={16} strokeWidth={1.6} className="flex-none text-fg-subtle transition-colors group-hover:text-fg" aria-hidden="true" />
      </button>
    </li>
  )
}

export default App
