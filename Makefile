.PHONY: test e2e package

# Every package's checks but the end-to-end suite.
test: frontend/node_modules
	$(MAKE) -C cli vet test
	$(MAKE) -C daemon vet test
	$(MAKE) -C extensions test
	cd frontend && npm run --silent typecheck && npm run --silent test && npm run --silent fmt:check

# ARGS picks files: make e2e ARGS=daemon/site.e2e.ts
e2e: frontend/node_modules
	$(MAKE) -C tests test

# The npm packages, built as a release builds them and tried out. The build shares frontend/ with an end-to-end run, so it holds that run's lock.
package: frontend/node_modules
	@lock=$$PWD/tests/.e2e/lock; mkdir -p tests/.e2e; \
	until mkdir $$lock 2>/dev/null; do echo "waiting for an e2e run"; sleep 5; done; \
	trap 'rmdir $$lock' EXIT; \
	node release/build.mjs $(or $(VERSION),0.0.0)
	node release/smoke.mjs

frontend/node_modules: frontend/package-lock.json
	cd frontend && npm ci --silent
	@touch $@
