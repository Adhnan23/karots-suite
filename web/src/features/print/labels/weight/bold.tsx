import { SANS_FAMILY } from '../../paper'
import type { LabelTemplateProps, WeightLabel } from '../kit'
import { BarRow, Hero, Text, scaleOf } from '../price/parts'
import { asPrice } from '.'

/** The weight big (where the shop put it), the other text small, the bars under the weight. */
export function BoldWeight({ d, paper }: LabelTemplateProps<WeightLabel>) {
  const p = asPrice(d)
  const k = scaleOf(paper)
  const pad = 14 * k
  const w = d.weightFirst ? p.first : p.second
  const other = d.weightFirst ? p.second : p.first
  const small = <Text d={p} slot={other} px={16 * k} style={{ marginTop: d.weightFirst ? 6 * k : 0 }} />
  return (
    <div style={{ height: '100%', padding: `${10 * k}px ${pad}px`, boxSizing: 'border-box', fontFamily: SANS_FAMILY, display: 'flex', flexDirection: 'column' }}>
      {!d.weightFirst && small}
      <Hero d={p} slot={w} px={60 * k} />
      <div style={{ marginTop: 'auto' }}><BarRow d={p} width={paper.w - 2 * pad} height={Math.round(54 * k)} digitsPx={Math.round(12 * k)} gap={10 * k} /></div>
      {d.weightFirst && small}
    </div>
  )
}
