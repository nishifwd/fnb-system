import { useEffect, useState } from 'react'
import { ApiError, api, type ChatBooking, type ChatInfo } from './api'

export type ChatLine = { role: 'user' | 'assistant', text: string, booking?: ChatBooking | null, failed?: boolean }

const conversationKey = 'fnb-chat-conversation'
const linesKey = 'fnb-chat-lines'

function savedLines(): ChatLine[] {
  try {
    const saved = sessionStorage.getItem(linesKey)
    return saved ? JSON.parse(saved) as ChatLine[] : []
  } catch {
    return []
  }
}

function savedConversation(): string | null {
  try { return sessionStorage.getItem(conversationKey) } catch { return null }
}

/**
 * One customer conversation with the assistant. It survives page reloads for the browser tab.
 */
export function useChat(tableToken: string | null) {
  const [info, setInfo] = useState<ChatInfo | null>(null)
  const [lines, setLines] = useState<ChatLine[]>(savedLines)
  const [conversationId, setConversationId] = useState<string | null>(savedConversation)
  const [busy, setBusy] = useState(false)
  const [chatFull, setChatFull] = useState(false)

  useEffect(() => {
    void api.csrf().then(() => api.chatInfo()).then(setInfo).catch(() => setInfo(null))
  }, [])

  useEffect(() => {
    try { sessionStorage.setItem(linesKey, JSON.stringify(lines.slice(-60))) } catch { /* Storage can be unavailable in private mode. */ }
  }, [lines])

  async function send(text: string) {
    const message = text.trim()
    if (!message || busy || chatFull) return
    setBusy(true)
    setLines((current) => [...current, { role: 'user', text: message }])
    try {
      const response = await api.sendChat({ conversation_id: conversationId, message, table_token: tableToken })
      setConversationId(response.conversation_id)
      try { sessionStorage.setItem(conversationKey, response.conversation_id) } catch { /* Keep the chat working without storage. */ }
      setLines((current) => [...current, { role: 'assistant', text: response.reply, booking: response.booking, failed: response.offline }])
    } catch (caught) {
      const full = caught instanceof ApiError && caught.status === 422 && caught.message.includes('chat is full')
      if (full) setChatFull(true)
      const reply = full
        ? caught.message
        : caught instanceof ApiError && caught.status === 429
          ? 'You are sending messages quickly. Please wait a moment and try again.'
          : caught instanceof ApiError && caught.status === 422
            ? caught.message
            : 'The assistant is not reachable right now. Please ask our staff for help.'
      setLines((current) => [...current, { role: 'assistant', text: reply, failed: true }])
    } finally { setBusy(false) }
  }

  function newChat() {
    try {
      sessionStorage.removeItem(conversationKey)
      sessionStorage.removeItem(linesKey)
    } catch { /* Nothing stored. */ }
    setConversationId(null)
    setLines([])
    setChatFull(false)
  }

  const suggestions = [
    'What are your opening hours?',
    'Is the food halal?',
    'What are your best sellers?',
    ...(info?.bookings_enabled ? ['I want to book a table'] : []),
    'Ada tempat letak kereta?',
  ]

  return { info, lines, busy, chatFull, send, newChat, suggestions }
}

export type Chat = ReturnType<typeof useChat>
