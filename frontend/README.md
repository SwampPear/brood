# frontend

brood's web interface, a Next app in TypeScript, styled with Tailwind. Blank for now.

## Running it

```sh
npm install
npm run dev        # 3000, or $PORT
npm run build
npm run typecheck
npm test           # vitest
npm run fmt
```

## Layout

```
src/app/          Next's router
src/components/   UI, by domain; core/ is the design system
tests/            Vitest tests, mirroring src/
```
