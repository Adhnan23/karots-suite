import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { slots } from '@/plugins/slots'
import { PluginSections } from './PluginSections'

describe('plugin sections on Appearance', () => {
  afterEach(() => { slots.appearanceSections.length = 0 })
  it('shows each plugin’s section in a fold with its title and hint', () => {
    slots.appearanceSections.push({ key: 'demo', title: 'Customer screen', hint: 'Split', Section: () => <p>pick a design</p> })
    render(<PluginSections />)
    expect(screen.getByText('Customer screen')).toBeTruthy()
    expect(screen.getByText('Split')).toBeTruthy()
    expect(screen.getByText('pick a design')).toBeTruthy()
  })
  it('shows nothing when no plugin adds one', () => {
    const { container } = render(<PluginSections />)
    expect(container.innerHTML).toBe('')
  })
})
