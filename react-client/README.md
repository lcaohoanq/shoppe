# Frontend demo

Run `pnpm install --frozen-lockfile` and `pnpm dev` in `react-client`. Open
[the catalog](http://localhost:4000/demo) or [the home page](http://localhost:4000/demo/home).
The existing React routes run under `/demo` with a sample account and MSW handlers.
No backend or Keycloak server is required. Use localhost or HTTPS for service workers.

The sample catalog, cart and order history are defined in `src/msw/demo.msw.ts`.
Reload to reset orders and sign back in as the sample shopper. Sign-in and registration
simulate the same account. Use dummy credentials only. External OAuth is disabled.

Run `pnpm exec vitest run tests/demo.test.jsx` for the storefront integration test.

# Docker

```bash
docker compose up vite-dev
docker compose up vite-prod
```
