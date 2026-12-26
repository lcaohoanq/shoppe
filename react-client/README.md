# Frontend demo

Run `pnpm install --frozen-lockfile` and `pnpm dev` in `react-client`. Open
[the catalog](http://localhost:4000/demo) or [the home page](http://localhost:4000/demo/home).
The existing React routes run under `/demo` with a sample account and MSW handlers.
No backend server is required. Use localhost or HTTPS for service workers.

The sample catalog, cart and order history are defined in `src/msw/demo.msw.ts`.
Reload to reset orders and sign back in as the sample shopper. Sign-in and registration
simulate the same account. Use dummy credentials only. External OAuth is disabled.

Run `pnpm exec vitest run tests/demo.test.jsx` for the storefront integration test.

# Docker

From the repository root, start React, the Go API and PostgreSQL with
`docker compose -f docker-compose-dev.yml up --build --watch`. Open [the frontend](http://localhost:4000).

For the frontend alone, run either command from `react-client/`.

```bash
docker compose up vite-dev
docker compose up vite-prod
```

The standalone production preview listens on [port 5173](http://localhost:5173).
For the API and database, use the [production stack](../README.md#chạy-bản-production-bằng-docker-compose).

The storefront uses the Go API for email sign-in.
