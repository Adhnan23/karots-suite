import { MutationCache, QueryCache, QueryClient } from '@tanstack/react-query'
import { redirectFor } from './session'

/** Pages with their own sign-in (Weigh & print) show it again instead of leaving. */
const OWN_SIGN_IN = ['/weigh']

/** Any query/mutation hitting an expired/locked/forced-PIN session navigates away. */
function onSessionError(err: unknown) {
  const to = redirectFor(err)
  if (OWN_SIGN_IN.some((p) => window.location.pathname === p || window.location.pathname.startsWith(`${p}/`))) return
  if (to && window.location.pathname !== to) window.location.assign(to)
}

export const queryClient = new QueryClient({
  queryCache: new QueryCache({ onError: onSessionError }),
  mutationCache: new MutationCache({ onError: onSessionError }),
  defaultOptions: { queries: { retry: (n, e) => !redirectFor(e) && n < 2 } },
})
