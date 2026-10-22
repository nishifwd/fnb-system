import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App.tsx'
import { CustomerOrderPage } from './components/CustomerOrderPage.tsx'

const customerToken = window.location.pathname.match(/^\/order\/([^/]+)\/?$/)?.[1]

createRoot(document.getElementById('root')!).render(
  <StrictMode>
  {customerToken ? <CustomerOrderPage token={customerToken} /> : <App />}
  </StrictMode>,
)
