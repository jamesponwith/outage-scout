# outage-scout: integration review

<!-- DRAFT. Sections 3 and 4 are filled in from the first live eval run; no numbers until then. -->

## 1. The customer problem

A card-authorization service depends on a cloud database, a CDN, an observability vendor, and a CI system. When one
of them degrades, the payments team usually hears about it from its own alerts, after customers are already seeing
declines. Vendor status pages lag, and they are spread across a dozen sites. The team wants one question answered on
demand: is anything we depend on failing right now, does it hit our region, how bad is it, and what's the source?

## 2. Integration design

**One search per dependency, not one per question.** Each dependency gets a single `auto` search limited to the
lookback window (`startPublishedDate`). The search sends:

- an `objective` that ranks vendor status pages, postmortems, and advisories first and excludes how-to and
  uptime-marketing pages
- `contents.highlights`, for evidence
- an `outputSchema` that returns up to five incidents with title, status, severity, start time, and summary

**Why `auto` and not `lite`:** `lite` returns a 400 for `outputSchema`, and the brief needs structured fields. **Why
not `deep`:** the eval measures whether its extra cost and latency pay off on this task (section 3).

**Citations come from Exa, not the model.** The schema has no source fields. Each brief's sources are taken from
`output.grounding`, which maps `incidents[i].<field>` to the pages that support it. That keeps the schema well inside
Exa's 10-property cap, and the citations can't be hallucinated.

**Production behavior:**

- Bounded retries (3) with full-jitter backoff on 429, 5xx, and network errors, honoring `Retry-After` when present.
- A per-attempt deadline, and a concurrency limit across dependencies.
- A hard budget per run on both calls and dollars. Each call reserves its list price before it is sent and settles to
  `costDollars.total` when it returns, so parallel calls can't overshoot the budget.
- One JSON log line per call with Exa's `requestId`, and a run summary with p50/p95 latency and spend.
- Findings are deduped across dependencies by normalized URL and title, because a single AWS incident surfaces under
  three manifest entries.

## 3. Eval results

<!-- pending live run: table from eval/report.md and 3-5 findings in plain sentences -->

## 4. What broke and how it was debugged

<!-- pending live run: real issues only -->

## 5. Product feedback for Exa, ranked

1. **Snapshot isn't on the Starter plan.** The feature built for reproducible evals isn't available to the developers
   most likely to be running one: people evaluating Exa before they pay. This eval runs against the live web, so a
   postmortem that moved since the incident counts as a miss. A small free Snapshot quota, such as the first 100
   requests, would make vendor bake-offs fairer to Exa.
2. **429 responses don't document `Retry-After`.** The OpenAPI spec lists only `x-request-id` on 429 responses, so
   clients have to guess how long to back off. Document the header if it is sent. If it isn't, sending it would stop
   every integrator from inventing their own backoff.
3. **No Go SDK.** The OpenAPI spec is good enough to write a client from in an afternoon. A generated Go client from
   the same spec would save every Go shop that afternoon.
