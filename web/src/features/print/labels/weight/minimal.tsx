import { SANS_FAMILY } from '../../paper'
import type { LabelTemplateProps, WeightLabel } from '../kit'
import { BarRow, Text, scaleOf } from '../price/parts'
import { asPrice } from '.'

/** Quiet: left-aligned, the other text light and the weight bold, one thin rule, smaller bars. */
export function MinimalWeight({ d, paper }: LabelTemplateProps<WeightLabel>) {
  const p = asPrice(d)
  const k = scaleOf(paper)
  const pad = 20 * k
  const text = (s: typeof p.first) => (s.key === 'weight'
    ? <Text d={p} slot={s} px={26 * k} weight={700} />
    : <Text d={p} slot={s} px={18 * k} weight={400} />)
  return (
    <div style={{ height: '100%', padding: `${14 * k}px ${pad}px`, boxSizing: 'border-box', fontFamily: SANS_FAMILY, display: 'flex', flexDirection: 'column' }}>
      {text(p.first)}
      {text(p.second)}
      <div style={{ height: Math.max(2, Math.round(2 * k)), background: '#000', margin: `${8 * k}px 0` }} />
      <div style={{ marginTop: 'auto' }}><BarRow d={p} width={paper.w - 2 * pad} height={Math.round(56 * k)} digitsPx={Math.round(12 * k)} gap={12 * k} /></div>
    </div>
  )
}
