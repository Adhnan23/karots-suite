import { fireEvent, render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'
import { Bar } from './LayoutPreview'

it('a cancelled drag forgets where it started, so the next move does not jump the bar', () => {
  const onDrag = vi.fn()
  render(<Bar vertical label="bar" onDrag={onDrag} />)
  const bar = screen.getByRole('separator', { name: 'bar' })
  bar.setPointerCapture = () => {}
  fireEvent.pointerDown(bar, { clientX: 100, pointerId: 1 })
  fireEvent.pointerCancel(bar, { pointerId: 1 })
  fireEvent.pointerMove(bar, { clientX: 400, pointerId: 1 })
  expect(onDrag).not.toHaveBeenCalled()
})

it('losing the pointer capture ends the drag too', () => {
  const onDrag = vi.fn()
  render(<Bar vertical label="bar2" onDrag={onDrag} />)
  const bar = screen.getByRole('separator', { name: 'bar2' })
  bar.setPointerCapture = () => {}
  fireEvent.pointerDown(bar, { clientX: 100, pointerId: 1 })
  fireEvent.lostPointerCapture(bar, { pointerId: 1 })
  fireEvent.pointerMove(bar, { clientX: 400, pointerId: 1 })
  expect(onDrag).not.toHaveBeenCalled()
})

it('PIC-3: the preview cards show pictures on top, beside the name, or none', async () => {
  vi.stubGlobal('ResizeObserver', class { observe() {} unobserve() {} disconnect() {} }) // jsdom has none
  const { LayoutPreview } = await import('./LayoutPreview')
  const shots = (pic: string, card = 'L') => {
    const { container, unmount } = render(<LayoutPreview w={1366} h={768} onChange={vi.fn()}
      layout={{ arr: 'PCY', fr: [0.43, 0.3, 0.27], split: 0, card, text: 100, pic }} />)
    const all = [...container.querySelectorAll('[data-sample-picture]')]
    unmount()
    return all
  }
  expect(shots('top').length).toBeGreaterThan(0)
  expect(shots('top').every((e) => e.className.includes('w-full'))).toBe(true)
  expect(shots('side').every((e) => e.className.includes('h-12'))).toBe(true)
  expect(shots('off')).toHaveLength(0)
  expect(shots('side', 'T').length).toBeGreaterThan(0) // List rows get a small one
})
