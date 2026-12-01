/** A value being drawn up: its name and optional price ("" = none, VAR-5). */
export type DraftValue = { text: string; price: string; whole: string; cost: string }

/** A level being drawn up on the New family screen: its shared values, and the
 * parents (by their value one level up) that have their own instead (VAR-2). */
export type DraftLevel = { name: string; values: DraftValue[]; own: { parent: string; skip: string[]; values: DraftValue[] }[] }

const same = (a: string, b: string) => a.trim().toLowerCase() === b.trim().toLowerCase()
const real = (vs: DraftValue[]) => vs.filter((v) => v.text.trim())

/** What a parent picks from at a level (VAR-2): the shared values it doesn't leave
 * out, then its own extras. */
export function choices(l: DraftLevel, parent: string | null): DraftValue[] {
  const own = parent === null ? undefined : l.own.find((o) => same(o.parent, parent))
  return [...real(l.values).filter((v) => !own?.skip.some((s) => same(s, v.text))), ...real(own?.values ?? [])]
}

/** Every combination the levels make, in picking order (mirrors the server's Expand, VAR-1). */
export function combos(levels: DraftLevel[]): DraftValue[][] {
  if (!levels.length) return []
  let out: DraftValue[][] = [[]]
  for (const l of levels) {
    out = out.flatMap((c) => choices(l, c.length ? c[c.length - 1].text : null).map((v) => [...c, v]))
  }
  return out
}

/** A combination's price (VAR-5): its last priced value's, else the family's. */
export const comboPrice = (c: DraftValue[], family: string) => [...c].reverse().find((v) => v.price.trim())?.price ?? family

/** The longest run of words every name starts with: the family's likely name. */
export function commonName(names: string[]): string {
  if (!names.length) return ''
  const split = names.map((n) => n.trim().split(/\s+/))
  const out: string[] = []
  for (let i = 0; i < split[0].length; i++) {
    const w = split[0][i]
    if (!split.every((s) => s.length > i + 1 && same(s[i], w))) break
    out.push(w)
  }
  return out.join(' ')
}

/** A product's values guessed from its name: what follows the family's name, the
 * last words one per later level and the rest the first level ("Case iPhone 14 Gold"
 * → iPhone 14 · Gold). Blank where the name doesn't say. */
export function guessValues(name: string, family: string, levels: number): string[] {
  let rest = name.trim()
  if (family && rest.toLowerCase().startsWith(family.trim().toLowerCase())) rest = rest.slice(family.trim().length)
  const words = rest.trim().split(/\s+/).filter(Boolean)
  const out = Array<string>(levels).fill('')
  for (let i = levels - 1; i > 0 && words.length > 1; i--) out[i] = words.pop() ?? ''
  out[0] = words.join(' ')
  return out
}

/** The rows worth saving: named ones, trimmed. */
export const named = <T extends { text: string }>(rows: T[]) => rows.filter((r) => r.text.trim()).map((r) => ({ ...r, text: r.text.trim() }))

type Money3 = { price: string; whole: string; cost: string }
const KEYS = ['price', 'whole', 'cost'] as const

/** What a value at level i sells at when its box is empty (VAR-5, 6) — the grey hint:
 * its parent's own amount, else "as <the nearest earlier level that sets one>", else
 * the family's. levels: each level's name and every value's amounts. */
export function inheritAt(levels: { name: string; values: Money3[] }[], i: number, family: Money3, parent?: Money3): Money3 {
  const out = { ...family }
  for (const k of KEYS) {
    if (parent?.[k]) { out[k] = parent[k]; continue }
    for (let j = i - 1; j >= 0; j--) {
      if (levels[j].values.some((v) => v[k])) { out[k] = `as ${levels[j].name.trim() || `level ${j + 1}`}`; break }
    }
  }
  return out
}
