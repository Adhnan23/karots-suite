.PHONY: battle proofs mutate mutate-clean test-all demo demo-fresh demo-web demo-dev docs-shots tour-shots demo-room-deploy agreement db-up db-down migrate test run types web build verify-portable dev test-web test-fresh e2e-seed check-core bootstrap plugins core-only verify setup shop shop-test support-pin
ENV = set -a && . ./.env && set +a &&

db-up:
	docker compose up -d --wait postgres
db-down:
	docker compose down
migrate: db-up
	$(ENV) go run ./cmd/server -migrate
run: db-up
	$(ENV) go run ./cmd/server
# Every package on its own copy of a seeded database (scripts/testdb), so they run
# side by side on all cores instead of one at a time on suite_db.
test:
	go build -o bin/testdb ./scripts/testdb
	$(ENV) ./bin/testdb template > /dev/null
	$(ENV) go test -exec "$(CURDIR)/bin/testdb exec" ./...
types:
	tygo generate
web: types
	cd web && bun install --frozen-lockfile && bun run build
	touch internal/spa/dist/.gitkeep
# The Demo Room's pages and chrome (cmd/demo only; never in a shop's SPA).
demo-web:
	cd web && bunx vite build --config demo/vite.config.ts
	touch internal/demo/ui/dist/.gitkeep
build: web
	CGO_ENABLED=0 GOAMD64=v1 go build -ldflags="-s -w" -o bin/karots-suite ./cmd/server
verify-portable:
	@file bin/karots-suite | grep -q "statically linked" \
	  && echo "OK: bin/karots-suite is statically linked (portable)" \
	  || { echo "FAIL: bin/karots-suite is NOT static"; exit 1; }
dev: db-up types
	$(ENV) air & cd web && bun run dev
# Random shop days against a throwaway shop (docs/rules, internal/battle): the
# long run. make test runs 200 steps; this runs KS_BATTLE_STEPS (default 20000).
# Detached with a log on disk: power cuts happen here.
battle:
	mkdir -p ~/.cache/karots-logs
	$(ENV) KS_BATTLE_STEPS=$${KS_BATTLE_STEPS:-20000} go test -count=1 -run Battle -timeout 6h ./internal/battle/ ./plugins/... \
		> ~/.cache/karots-logs/battle-$$(date +%Y%m%d-%H%M).log 2>&1; tail -20 ~/.cache/karots-logs/battle-*.log | tail -20

# The money maths proved in Lean (proofs/, Lean 4.15.0 in ~/.local/bin): check
# every proof and rewrite the cases Go and the till are held to.
proofs:
	cd proofs && lake build && ! grep -rn sorry Karots && lake exe cases

# Mutation testing (docs/rules/README.md): plant small mistakes in the money code and
# see which the tests miss. gremlins (Go, ~/.local/bin) copies the module per run,
# so its temp goes on disk, not /tmp; Stryker (web/stryker.config.json) runs only the
# money-maths tests. Detached, logs in ~/.cache/karots-logs/. Slow: by hand.
mutate:
	mkdir -p ~/.cache/karots-logs ~/.cache/karots-gremlins
	for p in sales cashregister cashflow expenses payout lockers customers; do \
		$(ENV) GOCACHE=$$HOME/.cache/karots-go-build-mutants TMPDIR=$$HOME/.cache/karots-gremlins gremlins unleash --workers 1 --timeout-coefficient 3 ./internal/features/$$p \
			> ~/.cache/karots-logs/gremlins-$$p.log 2>&1; echo "== $$p"; tail -4 ~/.cache/karots-logs/gremlins-$$p.log; done
	cd web && bunx stryker run > ~/.cache/karots-logs/stryker.log 2>&1; grep -E "All files|\.ts " ~/.cache/karots-logs/stryker.log

# After mutation work: the mutants' own Go cache and the replay copies (tens of GB; all rebuilt when next needed).
mutate-clean:
	rm -rf ~/.cache/karots-go-build-mutants/* ~/.cache/karots-gremlins/* ~/.cache/karots-mutant*/*

# Everything before a Release, side by side (Go, Vitest, Playwright, then check-core):
# about 10 min. COVER=1 adds the coverage map's numbers. Logs: ~/.cache/karots-logs/full-*.
test-all:
	scripts/full-run.sh; cat $$(ls -td ~/.cache/karots-logs/full-* | head -1)/summary.txt

test-web:
	cd web && bun run test

# Wipe the dev DB, migrate + seed it, then run every Go test. Several forked DB
# tests assume seeded reference rows (a category, unit, user) exist.
test-fresh: db-up
	$(ENV) go run ./cmd/server -reset -seed && $(ENV) go test ./...

# Fresh DB + the fixed e2e logins (0770000001 admin, 0770000002 cashier, PIN 1234)
# + the till fixtures (products/lots/customer/card account). Resets the dev DB.
e2e-seed: db-up
	$(ENV) go run ./cmd/server -reset
	docker compose exec -T postgres psql -U suite_user -d suite_db -v ON_ERROR_STOP=1 -f - < scripts/e2e-users.sql
	docker compose exec -T postgres psql -U suite_user -d suite_db -v ON_ERROR_STOP=1 -f - < scripts/e2e-till.sql

# Core never names a plugin (AGENTS.md hard rule); the generated plugin lists are core-only.
check-core:
	bash scripts/check-core.sh

# Per-shop build: opens the bootstrap app in the browser (pick plugins, target,
# install id). Scripts pass flags instead: go run ./cmd/bootstrap -plugins all -os windows
bootstrap:
	go run ./cmd/bootstrap
# A shop from shops.json → dist/<key>/ (karots-setup, install.conf, the binary): make shop S=al-raj (or S=all)
shop:
	go run ./cmd/bootstrap -shop $(S)
# A local Test build of one shop (nothing uploaded): make shop-test S=al-raj
shop-test:
	go run ./cmd/bootstrap -shop $(S) -test
# A shop's current support PIN (hourly): make support-pin ID=BB876E88
support-pin:
	go run ./cmd/server -support-pin $(ID)
# The installer for this PC (shop builds make their own per OS).
setup:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/karots-setup ./cmd/setup
# Dev: compile plugins into the working tree (P=all or P=clearance,requests).
# Never commit the result — make core-only puts the lists back (check-core enforces it).
plugins:
	go run ./cmd/bootstrap -write-only -plugins $(or $(P),all)
core-only:
	go run ./cmd/bootstrap -write-only -plugins none
# The Demo Room: dist/demo/karots-suite-demo-room (Linux) + .exe (Windows), every
# built-in shop's year built once and carried inside. Needs POS_SUPPORT_SECRET for
# its rotating unlock code (internal/demo/INSTALL_ID is its install id).
demo:
	$(ENV) go run ./cmd/bootstrap -demo
# The same, building every shop's year again even when nothing that shapes them changed.
demo-fresh:
	$(ENV) go run ./cmd/bootstrap -demo -fresh
# The Demo Room for this machine (dev): every plugin in the SPA, gated per shop;
# the file-mode PostgreSQL from the user cache (go test ./internal/filedb fetches it).
demo-dev:
	go run ./cmd/bootstrap -write-only -demo-list
	$(MAKE) web; s=$$?; go run ./cmd/bootstrap -write-only -plugins none; exit $$s
	$(MAKE) demo-web
	mkdir -p internal/filedb/bundle && cp $$(ls $${XDG_CACHE_HOME:-$$HOME/.cache}/karots-suite-filedb/*linux-amd64*.txz | tail -1) internal/filedb/bundle/postgres.txz
	go build -tags filemode -o bin/karots-demo ./cmd/demo; s=$$?; rm -rf internal/filedb/bundle; exit $$s
	./bin/karots-demo
# Screenshots for README + docs/guide (docs/images) from a running Demo Room
# (dist/demo/karots-suite-demo-room); DOCS_ONLY=<substring> retakes some.
docs-shots:
	cd web && DOCS_CODE=$$(cd .. && $(ENV) go run ./cmd/server -support-pin $$(cat internal/demo/INSTALL_ID) | grep -o 'PIN [0-9]*' | cut -d' ' -f2) bunx playwright test -c playwright.docs.config.ts
# The web Demo Room (demo.karots.lk) on the VPS: copy the built Demo Room up and restart it (deploy/demo-room/).
DEMO_HOST ?= 144.217.83.102
DEMO_DIR ?= docker/apps/fullstack/karots-demo-room
demo-room-deploy:
	ssh $(DEMO_HOST) 'mkdir -p $(DEMO_DIR)/cache && chmod 0777 $(DEMO_DIR)/cache' # the container runs as uid 1000
	scp deploy/demo-room/Dockerfile deploy/demo-room/docker-compose.yml dist/demo/karots-suite-demo-room $(DEMO_HOST):$(DEMO_DIR)/
	ssh $(DEMO_HOST) 'cd $(DEMO_DIR) && docker compose up -d --build && sleep 8 && docker logs --tail 5 karots-demo-room'
# The website's phone tour (docs/images/tour/<kind>) from a running Demo Room; DOCS_ONLY=<kind> retakes one.
tour-shots:
	cd web && DOCS_CODE=$$(cd .. && $(ENV) go run ./cmd/server -support-pin $$(cat internal/demo/INSTALL_ID) | grep -o 'PIN [0-9]*' | cut -d' ' -f2) bunx playwright test -c playwright.docs.config.ts tour.spec.ts
# The printable agreement a shop signs (Order Form with blanks + the terms from LICENSE).
agreement:
	cd web && bun docs-shots/agreement.ts
# Core is plugin-inert and still builds with no plugin at all.
verify: check-core
	go vet ./... && go build ./... && cd web && bunx tsc -b
