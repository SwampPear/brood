.PHONY: dev test e2e

# Ports are asked of the OS so two checkouts never fight over one; they still share the settings and projects folders unless BROOD_USER_DATA_DIR and BROOD_HOME say otherwise.
# Each half runs in a process group of its own (set -m), so either one stopping stops the other's whole group and nothing outside them, such as whatever ran make.
free_port = $$(node -e 'const s=require("net").createServer();s.listen(0,"127.0.0.1",()=>{console.log(s.address().port);s.close()})')

dev: frontend/node_modules
	@set -m; api=$(free_port); web=$(free_port); \
	echo "backend http://127.0.0.1:$$api — site http://127.0.0.1:$$web"; \
	(cd backend && BROOD_PORT=$$api BROOD_WEB_ORIGINS=http://127.0.0.1:$$web,http://localhost:$$web exec go run ./cmd/server) & backend=$$!; \
	(cd frontend && PORT=$$web NEXT_PUBLIC_API_URL=http://127.0.0.1:$$api exec npm run --silent dev) & site=$$!; \
	trap 'kill -TERM -$$backend -$$site 2>/dev/null' EXIT INT TERM; \
	while kill -0 $$backend 2>/dev/null && kill -0 $$site 2>/dev/null; do sleep 1; done; exit 1

test: frontend/node_modules
	cd backend && $(MAKE) vet test
	cd frontend && npm run --silent typecheck && npm run --silent test && npm run --silent fmt:check

# The frontend bakes the backend's address in at build time, so the backend's port is chosen before the build; runs share that build, so one waits for another.
e2e: frontend/node_modules e2e/node_modules
	@lock=$$PWD/e2e/.e2e/lock; mkdir -p e2e/.e2e; \
	until mkdir $$lock 2>/dev/null; do echo "waiting for another e2e run"; sleep 5; done; \
	trap "rmdir $$lock" EXIT; \
	api=$(free_port); web=$(free_port); \
	(cd backend && go build -o ../e2e/.e2e/bin/brood-backend ./cmd/server) && \
	(cd frontend && NEXT_PUBLIC_API_URL=http://127.0.0.1:$$api npm run --silent build) && \
	cd e2e && E2E_TELEMETRY_DISABLED=1 BROOD_E2E_API_PORT=$$api BROOD_E2E_WEB_PORT=$$web BROOD_E2E_BACKEND=$$PWD/.e2e/bin/brood-backend npx e2e run $(ARGS)

frontend/node_modules: frontend/package-lock.json
	cd frontend && npm install
	@touch $@

e2e/node_modules: e2e/package-lock.json
	cd e2e && npm install
	@touch $@
