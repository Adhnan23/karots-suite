import { createMemoryHistory, createRootRoute, createRoute, createRouter, Outlet, RouterProvider } from '@tanstack/react-router'
import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { slots } from '@/plugins/slots'
import { SecondScreen } from './second-screen'

function at(path: string) {
  const root = createRootRoute({ component: Outlet })
  const page = createRoute({ getParentRoute: () => root, path: '/second-screen', component: SecondScreen })
  const router = createRouter({ routeTree: root.addChildren([page]), history: createMemoryHistory({ initialEntries: [path] }) })
  render(<RouterProvider router={router} />)
}

describe('/second-screen (what Setup opens on a second monitor)', () => {
  afterEach(() => { slots.surfaces.length = 0 })
  it('shows the first surface that offers itself for a second screen', async () => {
    slots.surfaces.push({ key: 'plain', Surface: () => <p>plain</p> })
    slots.surfaces.push({ key: 'demo', Surface: ({ path }) => <p>{`second:${path}`}</p>, secondScreen: true })
    at('/second-screen')
    expect(await screen.findByText('second:')).toBeTruthy()
  })
  it('with none, says there is nothing to show', async () => {
    at('/second-screen')
    expect(await screen.findByText('Nothing to show on this screen')).toBeTruthy()
  })
})
