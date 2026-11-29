import type { LabelRequest, TillConfig } from '@/api/types.gen'
import type { LabelKind, PriceLabel, Slot, WeightLabel } from '../kit'
import { ClassicPrice } from '../price/classic'
import { barsFit } from '../price/parts'
import { BoldWeight } from './bold'
import { MinimalWeight } from './minimal'

/** The made-up bag Appearance and Settings draw. */
export const WEIGHT_SAMPLE: WeightLabel = {
  weight: '1.250 kg',
  weightFirst: false,
  other: { key: 'name', text: 'Red Rice (Kekulu)' },
  code: '98001234005678001250',
  otherLines: 1,
  otherSize: '2',
}

/** The weight label as the price parts read it: two texts in order, a CODE128. */
export const asPrice = (d: WeightLabel): PriceLabel => {
  const w: Slot = { key: 'weight', text: d.weight }
  return d.weightFirst
    ? { first: w, second: d.other, code: d.code, format: 'CODE128', firstLines: 1, secondLines: d.otherLines, firstSize: '3', secondSize: d.otherSize }
    : { first: d.other, second: w, code: d.code, format: 'CODE128', firstLines: d.otherLines, secondLines: 1, firstSize: d.otherSize, secondSize: '3' }
}

/** The weight sticker, core's second kind. */
export const WEIGHT_KIND: LabelKind<WeightLabel> = {
  kind: 'weight',
  label: 'Weight label',
  sample: WEIGHT_SAMPLE,
  styles: [
    { key: 'classic', label: 'Classic', Template: ({ d, paper }) => <ClassicPrice d={asPrice(d)} paper={paper} /> },
    { key: 'bold', label: 'Bold weight', Template: BoldWeight, fits: (d, p) => barsFit(14)(asPrice(d), p) },
    { key: 'minimal', label: 'Minimal', Template: MinimalWeight, fits: (d, p) => barsFit(20)(asPrice(d), p) },
  ],
}

const slot = (key: string | undefined, text: string): Slot =>
  !text.trim() || key === 'none' ? { key: 'none', text: '' } : { key: key || 'free', text: text.trim() }

/** A weight label request (what Classic prints) as the label a style draws: the
 * weight from its line, the other text with the shop's look for its line. */
export const toWeightLabel = (r: LabelRequest, weightFirst: boolean, cfg: Pick<TillConfig, 'labelFirstLines' | 'labelSecondLines' | 'labelFirstSize' | 'labelSecondSize'>): WeightLabel => ({
  weight: weightFirst ? r.top : r.bottom,
  weightFirst,
  other: weightFirst ? slot(r.bottomKey, r.bottom) : slot(r.topKey, r.top),
  code: r.code,
  otherLines: (weightFirst ? cfg.labelSecondLines : cfg.labelFirstLines) || 1,
  otherSize: (weightFirst ? cfg.labelSecondSize : cfg.labelFirstSize) || '2',
})
