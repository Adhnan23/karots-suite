# Karots Shelf Weigh & print link — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:executing-plans. Steps use checkbox (`- [ ]`) syntax.

**Goal:** a Weigh & print button in Karots Shelf's top bar that opens `<shop address>/weigh` in the phone's browser.

**Architecture:** Shelf-only button in the `isShelf` branch of `lib/screens/shop_screen.dart`'s app bar; a pure
`weighUrl` in `lib/shelf/weigh_link.dart`; `url_launcher` opens it outside the app.

**Tech Stack:** Flutter (repo `~/Projects/flutter/karots_suite_onboard`, Shelf flavour), `url_launcher`.

**Spec:** `docs/specs/2026-11-29-shelf-weigh-link.md`

## Global Constraints

- Karots Suite Onboard behaves exactly as before (button only under `isShelf`).
- No server change, no Users tick change.
- No AI attribution in commits.

## Review Focus

1. A shop address with a trailing slash → `http://x:3000/weigh`, never `//weigh` (test in Task 1).
2. Onboard (not Shelf) → no button (test in Task 1).
3. The browser can't be opened → a snackbar "Couldn't open the browser", no crash (Task 1).

---

### Task 1: The button

**Files:**
- Create: `lib/shelf/weigh_link.dart`, `test/shelf_weigh_link_test.dart`
- Modify: `lib/screens/shop_screen.dart` (the `isShelf` actions), `pubspec.yaml` (`url_launcher`)
- Docs (suite repo): `docs/guide/shelf.md`

**Interfaces:**
- Produces: `Uri weighUrl(String address)`; `Future<void> openWeigh(BuildContext context, String address)`.

- [ ] **Step 1: Failing tests** — `weighUrl('http://192.168.1.10:3000')` and `weighUrl('http://192.168.1.10:3000/')`
  → `http://192.168.1.10:3000/weigh`; a widget test: ShopScreen in Shelf shows the tooltip `Weigh & print`, in Onboard it
  doesn't (follow the repo's existing shop_screen widget test setup).
- [ ] **Step 2:** `flutter test test/shelf_weigh_link_test.dart` → FAIL.
- [ ] **Step 3:** add `url_launcher`; implement; the IconButton (`Icons.scale_outlined`, tooltip `Weigh & print`) before
  Lock calls `openWeigh(context, s.address)` (`LaunchMode.externalApplication`; false/throw → snackbar
  `Couldn't open the browser`).
- [ ] **Step 4:** `flutter test` → all pass; `flutter analyze` clean.
- [ ] **Step 5:** commit in the Flutter repo `feat(shelf): Weigh & print button opens the shop's /weigh page in the browser`;
  suite repo: `docs/guide/shelf.md` line, delete this plan and its spec, commit.
- [ ] **Step 6:** build the Shelf APK (`flutter build apk --flavor shelf -t lib/main_shelf.dart`), note its path.
