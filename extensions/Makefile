.PHONY: build test

# Each extension brood ships with, built into dist/<name>, to copy into extensions in brood's data folder.
names = charts
modules = $(names:%=%/node_modules)

build: $(modules)
	for name in $(names); do (cd $$name && npm run --silent build) || exit 1; done

test: $(modules)
	for name in $(names); do (cd $$name && npm run --silent typecheck && npm run --silent test && npm run --silent fmt:check) || exit 1; done

%/node_modules: %/package-lock.json
	cd $* && npm install --silent
	@touch $@
