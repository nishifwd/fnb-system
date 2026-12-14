import { lazy, StrictMode, Suspense } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import './print.css'
import { BrandingIcon } from './components/BrandingIcon'

// Customers, the clock-in tablet and staff each get only their own part of the app.
const App = lazy(() => import('./App.tsx'))
const CustomerOrderPage = lazy(() => import('./components/CustomerOrderPage.tsx').then((module) => ({ default: module.CustomerOrderPage })))
const CustomerChatPage = lazy(() => import('./components/CustomerChatPage.tsx').then((module) => ({ default: module.CustomerChatPage })))
const StorePage = lazy(() => import('./components/StorePage.tsx').then((module) => ({ default: module.StorePage })))
const KioskPage = lazy(() => import('./components/KioskPage.tsx').then((module) => ({ default: module.KioskPage })))

const customerToken = window.location.pathname.match(/^\/order\/([^/]+)\/?$/)?.[1]
const isChatPage = /^\/chat\/?$/.test(window.location.pathname)
const isKioskPage = /^\/kiosk\/?$/.test(window.location.pathname)
const isStorePage = /^\/store\/?$/.test(window.location.pathname)
const chatTableToken = new URLSearchParams(window.location.search).get('table')

const page = customerToken
  ? <CustomerOrderPage token={customerToken} />
  : isChatPage
    ? <CustomerChatPage tableToken={chatTableToken} />
    : isStorePage ? <StorePage /> : isKioskPage ? <KioskPage /> : <App />

createRoot(document.getElementById('root')!).render(
  <StrictMode><BrandingIcon /><Suspense fallback={null}>{page}</Suspense></StrictMode>,
)
