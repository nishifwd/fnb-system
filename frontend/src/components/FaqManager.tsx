import { useEffect, useState, type FormEvent } from 'react'
import { HelpCircle, MessageCircleQuestion, Pencil, Plus, Trash2 } from 'lucide-react'
import { api, type FaqEntry, type FaqInput, type UnansweredQuestion } from '../api'
import { Sheet } from './Sheet'
import { AlertBanner } from './uistacks/alert-banner'
import { Badge } from './uistacks/badge'
import { Button } from './uistacks/button'
import { EmptyState } from './uistacks/empty-state'
import { IconButton } from './uistacks/icon-button'
import { Input } from './uistacks/input'
import { Skeleton } from './uistacks/skeleton'
import { Switch } from './uistacks/switch'
import { Textarea } from './uistacks/textarea'
import { card, pageLead, pageTitle } from './ui'

const emptyForm: FaqInput = { question: '', answer: '', is_active: true }

export function FaqManager() {
  const [entries, setEntries] = useState<FaqEntry[] | null>(null)
  const [unanswered, setUnanswered] = useState<UnansweredQuestion[] | null>(null)
  const [form, setForm] = useState<FaqInput>(emptyForm)
  const [editingId, setEditingId] = useState<number | null>(null)
  const [open, setOpen] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')

  useEffect(() => {
    void Promise.all([api.faqs(), api.unansweredQuestions()])
      .then(([faqs, questions]) => { setEntries(faqs); setUnanswered(questions) })
      .catch((caught) => {
        setEntries([])
        setUnanswered([])
        setError(caught instanceof Error ? caught.message : 'Could not load the FAQ.')
      })
  }, [])

  function openNew(question = '') {
    setEditingId(null)
    setForm({ ...emptyForm, question })
    setError('')
    setMessage('')
    setOpen(true)
  }

  function edit(entry: FaqEntry) {
    setEditingId(entry.id)
    setForm({ question: entry.question, answer: entry.answer, is_active: entry.is_active })
    setError('')
    setMessage('')
    setOpen(true)
  }

  function close() {
    if (busy) return
    setOpen(false)
    setError('')
  }

  function reset() {
    setEditingId(null)
    setForm(emptyForm)
  }

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setError('')
    setMessage('')
    try {
      const saved = await api.saveFaq({ ...form, question: form.question.trim(), answer: form.answer.trim() }, editingId ?? undefined)
      setEntries((current) => editingId ? (current ?? []).map((entry) => entry.id === saved.id ? saved : entry) : [...(current ?? []), saved])
      setMessage(editingId ? 'Answer updated.' : 'Answer added. The assistant can use it right away.')
      reset()
      setOpen(false)
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not save the answer.')
    } finally { setBusy(false) }
  }

  async function remove(entry: FaqEntry) {
    if (!window.confirm(`Delete "${entry.question}"? The assistant will stop using this answer.`)) return
    setBusy(true)
    setError('')
    setMessage('')
    try {
      await api.deleteFaq(entry.id)
      setEntries((current) => (current ?? []).filter((item) => item.id !== entry.id))
      if (editingId === entry.id) reset()
      setMessage('Answer deleted.')
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Could not delete the answer.')
    } finally { setBusy(false) }
  }

  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-6">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div className="min-w-0">
          <p className="text-[13px] text-fg-muted">Customer assistant</p>
          <h1 className={pageTitle}>FAQ</h1>
          <p className={pageLead}>Answers the chat assistant can give customers. Opening hours, halal status, and the menu come from Business and Menu.</p>
        </div>
        <Button leadingIcon={<Plus />} onClick={() => openNew()}>Add answer</Button>
      </header>

      {!open && error && <AlertBanner variant="danger" title="Something went wrong">{error}</AlertBanner>}
      {message && <AlertBanner key={message} variant="success" title={message} dismissible onOpenChange={(visible) => { if (!visible) setMessage('') }} />}

      <section className={`${card} overflow-hidden`} aria-label="Answers">
        <div className="border-b border-border px-4 py-3 sm:px-5">
          <h2 className="text-sm font-semibold">Answers <span className="ml-1 font-normal text-fg-muted">{entries?.length ?? ''}</span></h2>
        </div>
        {entries === null
          ? <div className="grid gap-3 p-5" role="status" aria-label="Loading answers">{[0, 1, 2].map((index) => <Skeleton key={index} shape="block" height={64} radius={14} />)}</div>
          : entries.length === 0
            ? <EmptyState className="mx-auto px-4 py-10" size="sm" variant="first-use" title="No answers yet" description="Add common questions such as parking, wifi, or payment methods." primaryAction={{ label: 'Add answer', icon: <Plus />, onClick: () => openNew() }} />
            : <ul className="divide-y divide-border">
              {entries.map((entry) => (
                <li key={entry.id} className="flex items-start gap-3 px-4 py-3 sm:px-5">
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                      <p className="min-w-0 break-words text-sm font-medium">{entry.question}</p>
                      {!entry.is_active && <Badge tone="warning">Hidden from assistant</Badge>}
                    </div>
                    <p className="mt-0.5 line-clamp-2 whitespace-pre-line break-words text-[13px] leading-5 text-fg-muted">{entry.answer}</p>
                  </div>
                  <div className="flex flex-none items-center">
                    <IconButton aria-label={`Edit "${entry.question}"`} variant="ghost" disabled={busy} onClick={() => edit(entry)}><Pencil /></IconButton>
                    <IconButton aria-label={`Delete "${entry.question}"`} variant="ghost" className="text-danger-text" disabled={busy} onClick={() => void remove(entry)}><Trash2 /></IconButton>
                  </div>
                </li>
              ))}
            </ul>}
      </section>

      <section className={`${card} overflow-hidden`} aria-label="Questions the assistant could not match">
        <div className="flex items-center justify-between gap-3 border-b border-border px-4 py-3 sm:px-5">
          <h2 className="min-w-0 text-sm font-semibold">Questions the assistant could not match</h2>
          <span className="flex-none text-[13px] text-fg-muted">Latest 50</span>
        </div>
        <p className="px-4 pt-3 text-[13px] leading-5 text-fg-muted sm:px-5">Customers asked these, but nothing in your FAQ, menu, or business details matched well. Add an answer to help next time.</p>
        {unanswered === null
          ? <div className="grid gap-3 p-5" role="status" aria-label="Loading questions">{[0, 1].map((index) => <Skeleton key={index} shape="block" height={52} radius={14} />)}</div>
          : unanswered.length === 0
            ? <EmptyState className="mx-auto px-4 py-8" size="sm" variant="first-use" title="Nothing here yet" description="When a customer asks something the assistant cannot answer, it will show up here." />
            : <ul className="mt-2 divide-y divide-border border-t border-border">
              {unanswered.map((item) => (
                <li key={item.id} className="flex items-center gap-3 px-4 py-3 sm:px-5">
                  <span className="grid size-9 flex-none place-items-center rounded-full bg-subtle text-fg-muted" aria-hidden="true"><MessageCircleQuestion className="size-4" /></span>
                  <div className="min-w-0 flex-1">
                    <p className="break-words text-sm font-medium">{item.question}</p>
                    <p className="text-[13px] text-fg-muted">{new Date(item.asked_at).toLocaleString()}</p>
                  </div>
                  <Button size="sm" variant="outline" leadingIcon={<HelpCircle />} disabled={busy} onClick={() => openNew(item.question)}>Answer</Button>
                </li>
              ))}
            </ul>}
      </section>

      <Sheet
        open={open}
        title={editingId ? 'Edit answer' : 'Add answer'}
        description="The assistant uses this when a customer asks something similar."
        onClose={close}
        footer={<>
          <Button type="button" variant="ghost" disabled={busy} onClick={close}>Cancel</Button>
          <Button type="submit" form="faq-form" loading={busy}>{editingId ? 'Save answer' : 'Add answer'}</Button>
        </>}
      >
        {error && <AlertBanner variant="danger" title="Could not save this answer" className="mb-4">{error}</AlertBanner>}
        <form id="faq-form" className="grid gap-5" onSubmit={(event) => void save(event)}>
          <Input label="Customer question" value={form.question} onValueChange={(question) => setForm({ ...form, question })} required maxLength={500} placeholder="Do you have parking?" autoComplete="off" />
          <Textarea label="Answer" value={form.answer} onValueChange={(answer) => setForm({ ...form, answer })} required maxLength={3000} minRows={5} placeholder="Yes, there is free parking behind the building." />
          <Switch checked={form.is_active} onCheckedChange={(is_active) => setForm({ ...form, is_active })} label="Assistant can use this answer" description="Turn off to keep it saved but hide it from customers." />
        </form>
      </Sheet>
    </div>
  )
}
