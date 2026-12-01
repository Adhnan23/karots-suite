import { describe, expect, it } from 'vitest'
import { familyLabel } from './LabelsTab'

describe('a whole family\'s label (VAR-9)', () => {
  it('its barcode and name; one price, or the range when its variants differ', () => {
    expect(familyLabel({ name: 'Tape', barcode: '29001' }, ['200', '200'], 'Rs.')).toEqual({ code: '29001', top: 'Tape', bottom: 'Rs. 200.00' })
    expect(familyLabel({ name: 'Marker', barcode: '' }, ['150', '120', '180'], 'Rs.').bottom).toBe('Rs. 120.00 – Rs. 180.00')
    expect(familyLabel({ name: 'Empty', barcode: '' }, [], 'Rs.').bottom).toBe('')
  })
})
