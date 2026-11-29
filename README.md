# outage-scout

Tells a payments team when something they depend on is failing, ideally before their on-call notices.

You give it a manifest of the vendors and cloud services a service depends on. It uses [Exa](https://exa.ai) search to
find recent outages, incidents, and security advisories for each one, and returns a cited brief for each finding:
what broke, whether it hits your region, how bad it is, and where the information came from.

It also ships with a retrieval eval: 30 real past incidents, 8 query strategies, and recall, precision, latency, and
cost for each strategy. Results are in [`eval/report.md`](eval/report.md) and the integration review is in
[`docs/writeup.md`](docs/writeup.md).

## Run it

```sh
export EXA_API_KEY=...            # free Starter plan is enough
go run . scan --manifest manifest.yaml            # last 7 days, Markdown digest
go run . scan --since 720h --json                 # last 30 days, JSON briefs
go run . eval                                     # 240 calls, about $1.65; writes eval/report.md
go run . eval --only 1,3 --budget 0.50            # a subset of strategies, with a tighter budget
go test ./...                                     # offline
```

Every Exa call writes one JSON log line to stderr with its `requestId`, status, latency, and cost. Each run ends with
a summary line: calls, spend, p50/p95 latency.

## Sample digest

Real output from `scan --since 720h` on 2026-11-28 (4 calls, $0.028):

### Incident digest: card-authorizations

#### [HIGH] Datadog: Metrics queries disruption

- Status: resolved, started 2026-10-29T00:00:00Z
- Affects us: yes

Datadog experienced a major incident that disrupted metrics queries. The incident lasted approximately 149 minutes.

- [AI observability moved into the workflow · DevOps & Observability Market Pulse · OpsControl](https://opscontrol.co/market/devops/2026-11-02) (2026-11-02)

#### [HIGH] GitHub Actions: GitHub service degradation across products including Actions

- Status: resolved, started 2026-11-25T15:55:00Z
- Affects us: yes

High database load caused degraded performance and availability across multiple GitHub services including Actions. The incident disrupted operations until the load was successfully redistributed.

- [Investigating degraded experiences across GitHub products – incident 25 Nov 2026, 15:55 UTC – MicrosoftRadar](https://microsoftradar.com/incidents/github-qn8mfv6q5hlx-investigating-degraded-experiences-across-github-products/) (2026-11-25)
- [GitHub Investigates Degraded Experiences Across Products](https://www.technobezz.com/news/github-service-incident-9b7a7c8b) (2026-11-25)

#### [LOW] Cloudflare: Cloudflare Access Issue

- Status: resolved, started 2026-11-18T01:10:00Z
- Affects us: yes

Cloudflare experienced issues with its Access service that caused delays in making configuration changes. The incident lasted for one hour and thirty minutes and was rated as having minor impact.

- [Cloudflare outage on November 18, 2026: Cloudflare Access Issue](https://www.host-tracker.com/en/is-cloudflare-down/incidents/2026-11-18-0110) (2026-11-18)

#### [LOW] Cloudflare: Network Performance Issues in Miami

- Status: resolved, started 2026-11-20T05:00:00Z
- Affects us: yes

Cloudflare experienced network performance issues in its Miami datacenter. The disruption lasted for nine hours and twenty-seven minutes and was rated as having minor impact.

- [Cloudflare outage on November 20, 2026: Network Performance Issues in Miami](https://www.host-tracker.com/en/is-cloudflare-down/incidents/2026-11-20-0500) (2026-11-20)

#### [LOW] Cloudflare: Network Performance Issues in Washington, DC datacenter (IAD)

- Status: resolved, started 2026-11-20T20:35:00Z
- Affects us: yes

Cloudflare experienced network performance issues in its Washington, DC datacenter. The incident resulted in a disruption lasting eleven hours and nine minutes and was rated as having minor impact.

- [Cloudflare outage on November 20, 2026: Network Performance Issues in Washington, DC datacenter (IAD)](https://www.host-tracker.com/en/is-cloudflare-down/incidents/2026-11-20-2035) (2026-11-20)

## How it works

- **`exa/`**: a typed client for `POST /search`, written from Exa's [OpenAPI spec](https://exa.ai/docs/exa-spec.yaml)
  because Exa has no official Go SDK. It retries 429 and 5xx errors with full-jitter backoff and honors
  `Retry-After`. It sets a deadline on every attempt and enforces a hard request and dollar budget per run. The
  budget reserves the list price before each call and settles to `costDollars.total` after it, so concurrent calls
  can't overshoot.
- **`scout/`**: one `auto` search per dependency, limited to the lookback window. The query starts with Exa's
  recommended "Prefer a specific primary or official answer page." It sends an `objective` that ranks status pages,
  postmortems, and advisories first, an `outputSchema` that returns the incidents as JSON, and a `systemPrompt` with
  the keep/drop rules. Sources come from Exa's field-level `output.grounding`, not from the model. Findings are
  deduped across dependencies by normalized URL and title, because one AWS outage shows up under DynamoDB, Datadog,
  and GitHub Actions.
- **`eval/`**: runs each strategy against [`eval/golden.yaml`](eval/golden.yaml) and scores recall@10 of the canonical
  source, MRR, precision@10 by a keyword-and-date rubric, start-date accuracy of the structured output, latency, and
  cost.

## Not built

- Scheduled watching with the Exa Monitors API. `scan` from cron covers it for now.
- Dedupe across runs.
- Alert delivery.
- Exa Snapshot pinning in the eval, because Snapshot isn't on the Starter plan.

This is a demo, not a production service.
