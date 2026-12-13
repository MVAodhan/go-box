# Upstash Box API samples

Sanitized reference JSON for the endpoints used by `internal/upstash/`.
These are **not** captured from a live account — the wire shapes were verified
against the `@upstash/box` TypeScript SDK source
(https://github.com/upstash/box, `packages/sdk/src/client.ts` and
`packages/sdk/src/types.ts`, inspected 2026-12-13) and its unit-test fixtures.
IDs, names, and counters are synthetic.

Conventions confirmed during recon:

- Base URL: `https://us-east-1.box.upstash.com`; auth header `X-Box-Api-Key`.
- All timestamps (`created_at`, `updated_at`, `last_activity_at`, log
  `timestamp`) are **Unix seconds**.
- Error bodies are `{"error": "<message>"}` (see `error-unauthorized.json`).
- Unknown fields must be tolerated; the Go structs rely on `encoding/json`
  ignoring extras.

| File | Endpoint |
| --- | --- |
| `list-boxes.json` | `GET /v2/box` (bare array; optional `?label=`) |
| `get-box.json` | `GET /v2/box/{id}` |
| `box-status.json` | `GET /v2/box/{id}/status` |
| `box-logs.json` | `GET /v2/box/{id}/logs` |
| `error-unauthorized.json` | any endpoint, HTTP 401 |

## Capturing real samples

To replace these with live captures (redact IDs/names before committing), run
with your key exported:

```sh
curl -sS -H "X-Box-Api-Key: $UPSTASH_BOX_API_KEY" \
  https://us-east-1.box.upstash.com/v2/box | jq . > docs/samples/list-boxes.json

curl -sS -H "X-Box-Api-Key: $UPSTASH_BOX_API_KEY" \
  https://us-east-1.box.upstash.com/v2/box/<BOX_ID> | jq . > docs/samples/get-box.json
```
