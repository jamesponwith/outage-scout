# outage-scout

Tells a payments team when something they depend on is failing, ideally before their on-call notices.

You give it a manifest of the vendors and cloud services a service depends on. It uses [Exa](https://exa.ai) search to
find recent outages, incidents, and security advisories for each one, and returns a cited brief for each finding:
what broke, whether it hits your region, how bad it is, and where the information came from.

It also ships with a retrieval eval: 30 real past incidents, 7 query strategies, and recall, precision, latency, and
cost for each strategy. Results are in [`eval/report.md`](eval/report.md) and the integration review is in
[`docs/writeup.md`](docs/writeup.md).

## Run it

```sh
export EXA_API_KEY=...            # free Starter plan is enough
go run . scan --manifest manifest.yaml            # last 7 days, Markdown digest
go run . scan --since 720h --json                 # last 30 days, JSON briefs
go run . eval                                     # ~210 calls, about $2; writes eval/report.md
go run . eval --only 1,3 --budget 0.50            # a subset of strategies, with a tighter budget
go test ./...                                     # offline
```

Every Exa call writes one JSON log line to stderr with its `requestId`, status, latency, and cost. Each run ends with
a summary line: calls, spend, p50/p95 latency.

## Sample digest

<!-- replaced with real `scan` output after the first live run -->

## How it works

- **`exa/`**: a typed client for `POST /search`, written from Exa's [OpenAPI spec](https://exa.ai/docs/exa-spec.yaml)
  because Exa has no official Go SDK. It retries 429 and 5xx errors with full-jitter backoff and honors
  `Retry-After`. It sets a deadline on every attempt and enforces a hard request and dollar budget per run. The
  budget reserves the list price before each call and settles to `costDollars.total` after it, so concurrent calls
  can't overshoot.
- **`scout/`**: one `auto` search per dependency, limited to the lookback window. It sends an `objective` that ranks
  status pages, postmortems, and advisories first, plus an `outputSchema` that returns the incidents as JSON. Sources
  come from Exa's field-level `output.grounding`, not from the model. Findings are deduped across dependencies by
  normalized URL and title, because one AWS outage shows up under DynamoDB, Datadog, and GitHub Actions.
- **`eval/`**: runs each strategy against [`eval/golden.yaml`](eval/golden.yaml) and scores recall@10 of the canonical
  source, MRR, precision@10 by a keyword-and-date rubric, start-date accuracy of the structured output, latency, and
  cost.

## Not built

- Scheduled watching with the Exa Monitors API. `scan` from cron covers it for now.
- Dedupe across runs.
- Alert delivery.
- Exa Snapshot pinning in the eval, because Snapshot isn't on the Starter plan.

This is a demo, not a production service.
