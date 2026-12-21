.PHONY: e2e

# The end-to-end suite now lives outside old/.
e2e:
	$(MAKE) -C ../tests test

frontend/node_modules: frontend/package-lock.json
	cd frontend && npm ci --silent
	@touch $@
