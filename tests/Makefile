.PHONY: test

# Builds the daemon, the extensions and the frontend, then runs the suite on two free ports. ARGS picks files: make test ARGS=daemon/config.e2e.ts
test: node_modules
	@lock=$$PWD/.e2e/lock; mkdir -p .e2e; \
	until mkdir $$lock 2>/dev/null; do echo "waiting for another e2e run"; sleep 5; done; \
	trap 'rmdir $$lock' EXIT; \
	api=$$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1])'); \
	web=$$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1])'); \
	mkdir -p .e2e/bin && (cd ../brood && go build -o ../tests/.e2e/bin/brood .) && \
	$(MAKE) -C ../extensions build && \
	(cd ../frontend && NEXT_PUBLIC_API_URL=http://127.0.0.1:$$api npm run --silent build) && \
	E2E_TELEMETRY_DISABLED=1 BROOD_E2E_API_PORT=$$api BROOD_E2E_WEB_PORT=$$web BROOD_E2E_BROOD=$$PWD/.e2e/bin/brood BROOD_E2E_EXTENSIONS=$$PWD/../extensions/dist BROOD_E2E_FRONTEND=$$PWD/../frontend npx e2e run $(ARGS)

node_modules: package-lock.json
	npm install
