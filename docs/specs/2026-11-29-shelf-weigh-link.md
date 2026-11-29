# Karots Shelf: a Weigh & print link

Status: short design, approved by the user 2026-11-29. Deleted with its plan when done.

**Why:** staff at the weighing bench already carry Karots Shelf. Weigh & print (`/weigh`) works in any phone's
browser, so Shelf only needs to open it — no second copy of the screen (user, 2026-11-29: "just add a redirection
link … it already knows the shop's address").

**Goal:** a **Weigh & print** button (scale icon) in Shelf's top bar, beside Lock, opens the phone's browser at
`<shop address>/weigh` (the address Shelf signed in with, e.g. `http://192.168.1.10:3000`).

**Non-goals:** no weigh screen inside Shelf; no Users tick split (the user dropped it with the copy: `/weigh` has
its own sign-in for every role); no server change; Karots Suite Onboard unchanged (the button sits in the
`isShelf` branch of the shared app bar).

**Approaches:** (1) open the browser — picked; (2) Shelf's own weigh screen — ruled out by the user; (3) an in-app
web view — loses the browser's remembered sign-in.

**How:** `url_launcher` (external application mode); a pure `weighUrl(address)` (trailing slash trimmed); a test
that the URL is right and the button shows only in Shelf. Docs: `docs/guide/shelf.md`. Then a Shelf APK build.
