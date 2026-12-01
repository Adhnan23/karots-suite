import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { DataList, groupRows } from './DataList'

type R = { id: number; name: string; fam?: string }
const rows: R[] = [{ id: 1, name: 'Tape' }, { id: 2, name: 'Case S21 Black', fam: 'Case' }, { id: 3, name: 'Glue' }, { id: 4, name: 'Case S22 Blue', fam: 'Case' }]
const group = (r: R) => (r.fam ? { key: r.fam, head: <b>{r.fam} family</b> } : null)

afterEach(cleanup)

describe('DataList groups (VAR-20)', () => {
  it('a group sits where its first row was, holding every member', () => {
    const items = groupRows(rows, group)
    expect(items).toHaveLength(3)
    expect(items[1]).toEqual({ group: expect.objectContaining({ key: 'Case' }), rows: [rows[1], rows[3]] })
  })
  it('starts folded; opening shows the variants', () => {
    render(<DataList label="Products" rows={rows} rowKey={(r) => r.id} group={group} columns={[{ key: 'n', header: 'Name', cell: (r) => r.name }]} />)
    const table = screen.getByRole('table', { name: 'Products' })
    expect(within(table).queryByText('Case S21 Black')).toBeNull()
    fireEvent.click(within(table).getByRole('button', { name: /Case family/ }))
    expect(within(table).getByText('Case S21 Black')).toBeTruthy()
    expect(within(table).getByText('Case S22 Blue')).toBeTruthy()
  })
  it('opened = a search: groups start open', () => {
    render(<DataList label="Products" opened rows={rows} rowKey={(r) => r.id} group={group} columns={[{ key: 'n', header: 'Name', cell: (r) => r.name }]} />)
    expect(within(screen.getByRole('table', { name: 'Products' })).getByText('Case S22 Blue')).toBeTruthy()
  })
})

describe('DataList group cells', () => {
  it("a group's own figures sit under their columns, folded or not, and say how many it holds", () => {
    const g = (r: R) => (r.fam ? { key: r.fam, head: <b>{r.fam} family</b>, cells: { qty: <i>total 5</i> } } : null)
    render(<DataList label="Stock" rows={rows} rowKey={(r) => r.id} group={g}
      columns={[{ key: 'n', header: 'Name', cell: (r) => r.name }, { key: 'qty', header: 'Qty', num: true, cell: () => '1' }]} />)
    const table = screen.getByRole('table', { name: 'Stock' })
    expect(within(table).getByText('total 5')).toBeTruthy()
    expect(within(table).getByText('2 variants')).toBeTruthy()
  })
})
