import { X } from 'lucide-react'
import { useState } from 'react'
import { cn } from '@/lib/utils'

/** One value: id 0 = new (not saved yet). */
export type Chip = { id: number; text: string }

const same = (a: string, b: string) => a.trim().toLowerCase() === b.trim().toLowerCase()

/** A level's values as chips: type and Enter (or a comma) adds, tap a chip to
 * rename it, × removes. A value already there isn't added twice (VAR-1). */
export function ValueChips({ label, items, onChange, placeholder }: { label: string; items: Chip[]; onChange: (items: Chip[]) => void; placeholder?: string }) {
  const [draft, setDraft] = useState('')
  const [editing, setEditing] = useState(-1)
  const [edit, setEdit] = useState('')

  function add(text: string) {
    const parts = text.split(',').map((s) => s.trim()).filter(Boolean)
    const next = [...items]
    for (const p of parts) if (!next.some((c) => same(c.text, p))) next.push({ id: 0, text: p })
    onChange(next)
    setDraft('')
  }
  function rename(i: number) {
    const t = edit.trim()
    if (t && !items.some((c, j) => j !== i && same(c.text, t))) onChange(items.map((c, j) => (j === i ? { ...c, text: t } : c)))
    setEditing(-1)
  }

  return (
    <div role="group" aria-label={label} className="flex min-h-[var(--control-h)] flex-wrap items-center gap-1.5 rounded-[var(--radius-sm)] border border-border bg-muted px-2 py-1.5 focus-within:ring-2 focus-within:ring-ring">
      {items.map((c, i) => editing === i ? (
        <input key={`e${i}`} autoFocus aria-label={`Rename ${c.text}`} value={edit} onChange={(e) => setEdit(e.target.value)}
          onBlur={() => rename(i)} onKeyDown={(e) => { if (e.key === 'Enter') { e.preventDefault(); rename(i) } if (e.key === 'Escape') { e.preventDefault(); setEditing(-1) } }}
          className="h-7 w-28 rounded-pill border border-selected bg-card px-2.5 text-[13px] outline-none" />
      ) : (
        <span key={`${c.id}-${c.text}`} className={cn('inline-flex h-7 items-center gap-0.5 rounded-pill bg-card pl-2.5 text-[13px] font-semibold text-foreground shadow-[var(--shadow)]', c.id === 0 && 'bg-brand-soft')}>
          <button type="button" onClick={() => { setEditing(i); setEdit(c.text) }} className="outline-none focus-visible:underline">{c.text}</button>
          <button type="button" aria-label={`Remove ${c.text}`} onClick={() => onChange(items.filter((_, j) => j !== i))}
            className="grid h-7 w-7 place-items-center rounded-pill text-faint hover:text-danger"><X size={13} /></button>
        </span>
      ))}
      <input aria-label={`Add to ${label}`} value={draft} placeholder={items.length ? 'Add…' : (placeholder ?? 'Type a value, Enter')}
        onChange={(e) => (e.target.value.endsWith(',') ? add(e.target.value) : setDraft(e.target.value))}
        onKeyDown={(e) => {
          if (e.key === 'Enter') { e.preventDefault(); if (draft.trim()) add(draft) }
          if (e.key === 'Backspace' && !draft && items.length) onChange(items.slice(0, -1))
        }}
        onBlur={() => draft.trim() && add(draft)}
        className="h-7 min-w-24 flex-1 bg-transparent px-1 text-[14px] outline-none placeholder:text-faint" />
    </div>
  )
}
