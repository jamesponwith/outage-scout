# outage-scout: integration review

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
- a `systemPrompt` that holds the keep/drop rules (only this dependency, never guess a field), so the rules filter the
  synthesized output instead of steering retrieval

The query starts with "Prefer a specific primary or official answer page.", which is Exa's own recommended steer for
questions a primary source should settle. The eval measures whether it helps (section 3). The request leaves
`numResults` and `category` at their defaults.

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

There are 30 real incidents, each with a hand-checked canonical source (vendor postmortem, status page, or NVD
record), and 8 query strategies, for 240 calls per run ($1.65). The full table and per-incident ranks are in
[`eval/report.md`](../eval/report.md). Numbers below are means of three runs on 2026-11-29.

| Strategy | Recall@10 | Precision@10 | p95 | $/query |
|---|---|---|---|---|
| `lite`, keyword | 67% | 92% | 0.4s | $0.004 |
| `lite`, keyword + date filter | 43% | 97% | 0.4–1.4s | $0.004 |
| `auto`, natural language (± `objective`) | 72% | 89% | 0.4–4.5s | $0.007 |
| `auto`, NL + date filter | 50% | 97% | 1.4–3.2s | $0.007 |
| `deep`, NL + objective + schema | 74% | 91% | 3.1–5.9s | $0.012 |

What it means for the integration:

- **Default to `lite` for watching; use `auto` when one search must find the source or fill fields.** `lite` got
  93% of `auto`'s recall at 57% of the cost, and found the same incidents every run.
- **Don't use hard date filters for incident search.** They cut recall by 20 to 27 points in every run. AWS's postmortem pages
  carry no `publishedDate` in Exa, so a date window drops the most authoritative source. Filter on the incident
  date the model extracts instead.
- **`deep` isn't worth it here.** It averaged two points more recall than `auto` for 1.7x the cost.
- **`objective` and the "official page" prefix did nothing measurable.**
- **One live run is noisy.** Same-day runs moved `auto` by up to two incidents; the day before, it scored 63%
  (three flips from Exa's results, one from scorer fix 4 below). Pin with Snapshot or average runs.
- **Most misses are about what counts as canonical.** For CVEs Exa prefers CISA and vendor advisories to NVD, which
  I'd defend. Define canonical as a set of sources, not one URL.

## 4. What broke and how it was debugged

1. **The first raw API check returned 402 "Payment required".** The Keychain entry holding the key was empty, so
   the request went out with a blank `x-api-key`. Exa answers that with a 5 KB x402 crypto-payment offer, not a 401,
   so the first guess was billing. Checking the stored key's length found it. The CLI already refuses to start
   without a key.
2. **Old incidents in a 30-day scan.** The first live scan reported a 2023 Datadog outage and the October 2025 AWS
   outage. `startPublishedDate` filters by page publication date, and recap articles about old outages get published
   every week. Fix: drop briefs whose extracted `startedAt` is before the window (`scout.InWindow`).
3. **The same request returned different incident sets.** Three identical scans within three minutes reported 2,
   then 0, then 1 GitHub Actions incidents. The logs couldn't tell "Exa returned nothing" from "my filter dropped
   it", so each dependency now logs `returned` and `kept` counts with the `requestId`. Synthesis varies between
   calls, so a watch loop should union findings across runs rather than trust any single one.
4. **Canonical sources scored as misses.** The Google Cloud status page came back as `...?authuser=1`. URL
   normalization now drops query parameters except `id`.
5. **Wrong timezone on a start time.** For the October 2025 AWS outage, the brief said `2025-10-19T23:48Z`. AWS's
   postmortem says 11:48 PM PDT, which is 06:48Z on October 20. The model read local time as UTC. I didn't fix it;
   it's a reason not to page anyone on an extracted timestamp.
6. **Aggregators instead of status pages.** Live briefs cite host-tracker.com and news recaps over vendor status
   pages. Next step: call `/contents` on each vendor's known status-page URL, and
   use search for discovery only.

## 5. Product feedback for Exa, ranked

1. **A missing API key returns 402 with a crypto-payment payload.** Every new integrator whose env var doesn't load
   hits this first. It reads as a billing problem, not a configuration one. Return 401 "missing API key" when no key
   is sent, and keep x402 for clients that opt in.
2. **Official postmortems have no `publishedDate`, and date filters drop them silently.** At least AWS's
   `/message/` pages are affected. This is documented, but the response doesn't say how many results
   were dropped. A `warnings` entry ("N undated results excluded") would have saved
   an eval run.
3. **Structured output isn't stable across identical calls.** For alerting, "is this incident real" shouldn't depend
   on which run you looked at. A determinism or seed option, or a documented expectation, would help.
4. **Snapshot isn't on the Starter plan.** The feature built for reproducible evals isn't available to the developers
   most likely to run one: people evaluating Exa before they pay. A small free quota would make bake-offs fairer
   to Exa.
5. **429 responses don't document `Retry-After`.** The OpenAPI spec lists only `x-request-id`, so clients have to
   guess how long to back off. There's no Go SDK; the spec was enough to write one.
