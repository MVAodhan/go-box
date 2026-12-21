# Upstash Box: Agent vs. Terminal Environment Variables

Notes on whether Upstash Box agents and their terminal share environment
variables, and why a configured model didn't carry over to a GUI-invoked
OpenCode agent.

## 1. What the docs actually say about env vars

From the Security & Secrets page (the Quickstart doesn't cover this):

> "You can pass environment variables when creating a box. These are available to
> **all code running inside the box, including your agent and any user-submitted
> code**."

So box-level `env` vars **are** visible to everything in the container — the
terminal/shell and the agent alike. In that sense they *are* shared.

But there's a critical caveat at the bottom of that same page:

> "The built-in agent runner uses **its own isolated environment that overrides
> these per-run**."

So the built-in agent runner (the one you configure via
`agent: { harness, model, apiKey }`) runs in its own isolated environment that
overrides the box env vars for that run. It's not a clean "they share everything"
— the agent runner is deliberately isolated. That's the grain of truth behind the
claim that "agents and the terminal don't share environment variables."

## 2. The model is agent config, not an env var

The `model` you "sent to the agent" lives in the **agent configuration**
(`agent.model`), not in `env`. So "the OpenCode agent didn't inherit the model" is
a *different* issue from env-var sharing. Two things worth checking:

- **Confirm the model actually landed on the box.** `GET /v2/box/{id}` returns
  `agent` and `model` fields — the `Box` struct (`internal/upstash/types.go`) and
  the detail panel (`BoxInfo` in `service_types.go`) already surface both. If
  `model` is empty on the box, that's the bug, not an env-var issue.
- **How you invoked it matters.** If you launched `opencode` directly in the
  terminal rather than through the box's configured agent runner, that CLI uses
  its *own* config, not the box's agent config.

## 3. What this project actually sends

Tracing `internal/upstash/lifecycle.go` → `Create()`, the app sends `agent` +
`model` flattened in the POST body, but it does **not** send:

- the **provider API key** (e.g. `ANTHROPIC_API_KEY` / `OPENCODE_API_KEY`), and
- any `env` variables.

Important distinction: `UPSTASH_BOX_API_KEY` authenticates to the **Upstash Box
API itself** — it is *not* the agent's provider key. Since the provider key is
omitted, per the Agent docs the run falls back to "the key saved for that provider
in the Upstash Console."

---

Sources:

- https://upstash.com/docs/box/overall/security (Security & Secrets)
- https://upstash.com/docs/box/overall/agent (Agent)
- https://upstash.com/docs/box/overall/quickstart (Quickstart)
