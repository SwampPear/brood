.PHONY: test

test: frontend/node_modules
	cd backend && $(MAKE) vet test
	cd frontend && npm run --silent typecheck && npm run --silent test && npm run --silent fmt:check

frontend/node_modules: frontend/package-lock.json
	cd frontend && npm install
	@touch $@
