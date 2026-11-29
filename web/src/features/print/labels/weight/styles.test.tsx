import { BinaryBitmap, GlobalHistogramBinarizer, MultiFormatOneDReader, RGBLuminanceSource } from '@zxing/library'
import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import type { LabelRequest, TillConfig } from '@/api/types.gen'
import { BAR_QUIET, barModules } from '../codes'
import { paperOf } from '../kit'
import { LabelPage } from '../picture'
import { kindOf, labelKinds } from '../registry'
import { toWeightLabel, WEIGHT_KIND, WEIGHT_SAMPLE } from '.'

function drawn(style: string, size: string) {
  const el = document.createElement('div')
  el.innerHTML = renderToStaticMarkup(<LabelPage kind="weight" data={WEIGHT_SAMPLE} paper={paperOf(size)} style={style} />)
  const svg = el.querySelector('[data-code="bars"]')
  const module = svg ? Number(/h(\d+)v/.exec(svg.querySelector('path')!.getAttribute('d')!)![1]) : 0
  return { el, module, width: Number(svg?.getAttribute('width') ?? 0), style: (el.firstElementChild as HTMLElement).dataset.labelStyle }
}

function decodeBars(code: string, module: number) {
  const mods = barModules(code, 'CODE128')!
  const w = (mods.length + 2 * BAR_QUIET) * module
  const px = new Uint8ClampedArray(w * 8)
  for (let y = 0; y < 8; y++) for (let x = 0; x < w; x++) px[y * w + x] = mods[Math.floor(x / module) - BAR_QUIET] ? 0 : 255
  return new MultiFormatOneDReader(new Map()).decode(new BinaryBitmap(new GlobalHistogramBinarizer(new RGBLuminanceSource(px, w, 8)))).getText()
}

describe('the weight label kind (LBL-2)', () => {
  it('is in the registry, after Price, with Classic first', () => {
    expect(labelKinds().map((k) => k.kind).slice(0, 2)).toEqual(['price', 'weight'])
    expect(kindOf('weight')?.label).toBe('Weight label')
    expect(WEIGHT_KIND.styles.map((s) => s.key)).toEqual(['classic', 'bold', 'minimal'])
  })
  for (const size of ['50x25', '100x50'])
    for (const s of ['classic', 'bold', 'minimal'])
      it(`${s} at ${size}: the weight, the other text, and bars that scan back inside the paper`, () => {
        const d = drawn(s, size)
        expect(d.style).toBe(s)
        expect(d.el.textContent).toContain('1.250 kg')
        expect(d.el.textContent).toContain('Red Rice (Kekulu)')
        expect(d.el.textContent).not.toMatch(/Rs/)
        expect(d.module).toBeGreaterThanOrEqual(2)
        expect(d.width).toBeLessThanOrEqual(paperOf(size).w)
        expect(decodeBars(WEIGHT_SAMPLE.code, d.module)).toBe(WEIGHT_SAMPLE.code)
      })
})

describe('toWeightLabel', () => {
  const cfg = { labelFirstLines: 2, labelSecondLines: 1, labelFirstSize: '2', labelSecondSize: '4' } as TillConfig
  const req = (r: Partial<LabelRequest>): LabelRequest => ({ productId: 1, code: '98000001000000001250', format: 'CODE128', top: '1.250 kg', bottom: 'Rice', topKey: 'weight', bottomKey: 'name', count: 1, size: '50x25', ...r })
  it('weight first: the weight from the top, the other from the bottom with the second text’s look', () => {
    expect(toWeightLabel(req({}), true, cfg)).toEqual({ weight: '1.250 kg', weightFirst: true, other: { key: 'name', text: 'Rice' }, code: '98000001000000001250', otherLines: 1, otherSize: '4' })
  })
  it('weight last: the other from the top with the first text’s look', () => {
    expect(toWeightLabel(req({ top: 'Rice', topKey: 'name', bottom: '1.250 kg', bottomKey: 'weight' }), false, cfg))
      .toMatchObject({ weight: '1.250 kg', weightFirst: false, other: { key: 'name', text: 'Rice' }, otherLines: 2, otherSize: '2' })
  })
})
