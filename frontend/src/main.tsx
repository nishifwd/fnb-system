import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import './print.css'
import App from './App.tsx'
import { CustomerOrderPage } from './components/CustomerOrderPage.tsx'
import { CustomerChatPage } from './components/CustomerChatPage.tsx'
import { StorePage } from './components/StorePage.tsx'
import { KioskPage } from './components/KioskPage.tsx'
import { BrandingIcon } from './components/BrandingIcon'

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
  <StrictMode><BrandingIcon />{page}</StrictMode>,
)
