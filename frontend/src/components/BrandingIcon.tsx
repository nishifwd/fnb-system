import { useEffect } from 'react'
import { api } from '../api'

export function BrandingIcon() {
  useEffect(() => {
    let active = true
    let requestId = 0
    const updateIcon = () => {
      const currentRequest = ++requestId
      void api.storefront().then((store) => {
        if (!active || currentRequest !== requestId) return
        const href = store.logo_url || '/icons/favicon-64.png?v=5'
        const existingIcon = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
        if (existingIcon?.getAttribute('href') === href) return

        const icon = document.createElement('link')
        icon.rel = 'icon'
        icon.href = href
        if (!store.logo_url) {
          icon.type = 'image/png'
          icon.sizes.add('64x64')
        }
        existingIcon?.remove()
        document.head.appendChild(icon)
      }).catch(() => {})
    }
    updateIcon()
    window.addEventListener('focus', updateIcon)
    window.addEventListener('business-logo-changed', updateIcon)
    return () => {
      active = false
      window.removeEventListener('focus', updateIcon)
      window.removeEventListener('business-logo-changed', updateIcon)
    }
  }, [])
  return null
}

