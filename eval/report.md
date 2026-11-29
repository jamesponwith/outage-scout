# Retrieval eval: 30 incidents x 8 strategies

Generated 2026-11-29 06:10 UTC by `outage-scout eval`. Live web, not pinned with Exa Snapshot (not on the Starter plan), so pages that moved or were re-dated since the incident count against recall.

| Strategy | Recall@10 | MRR | Precision@10 | Start date ±1d | p50 | p95 | $/query | Errors |
|---|---|---|---|---|---|---|---|---|
| lite / keyword | 20/30 (67%) | 0.58 | 92% | n/a | 0.3s | 0.4s | $0.0040 | 0 |
| lite / keyword + dates | 13/30 (43%) | 0.42 | 98% | n/a | 0.3s | 0.4s | $0.0040 | 0 |
| auto / natural language | 23/30 (77%) | 0.67 | 89% | n/a | 0.3s | 1.0s | $0.0070 | 0 |
| auto / NL + objective | 23/30 (77%) | 0.67 | 88% | n/a | 1.0s | 4.5s | $0.0070 | 0 |
| auto / NL + dates | 15/30 (50%) | 0.50 | 97% | n/a | 1.7s | 3.2s | $0.0070 | 0 |
| auto / official prefix + objective | 21/30 (70%) | 0.65 | 90% | n/a | 0.3s | 2.1s | $0.0070 | 0 |
| auto / NL + objective + schema | 23/30 (77%) | 0.67 | 89% | 27/30 | 1.1s | 1.4s | $0.0070 | 0 |
| deep / NL + objective + schema | 23/30 (77%) | 0.67 | 90% | 30/30 | 1.8s | 3.1s | $0.0120 | 0 |

Recall@10: share of incidents with a canonical source (vendor postmortem, status page, or NVD/CVE record) in the top 10. MRR: mean reciprocal rank of that source. Precision@10: share of returned results that name the dependency and, when dated, were published from 3 days before to 60 days after the incident (keyword rubric, see `eval.Judge`). Latency is client-side, including retries. Cost is Exa's `costDollars.total`.

## Per-incident rank of the canonical source (- = not in top 10)

| Incident | S1 | S2 | S3 | S4 | S5 | S6 | S7 | S8 |
|---|---|---|---|---|---|---|---|---|
| aws-2025-10-dynamodb-dns | - | - | - | - | - | - | - | - |
| aws-2021-12-us-east-1-network | - | - | 1 | 1 | 1 | 1 | 1 | 1 |
| aws-2020-11-kinesis | 1 | - | 1 | 1 | - | 1 | 1 | 1 |
| aws-2017-02-s3 | 1 | - | 1 | 1 | - | 1 | 1 | 1 |
| aws-2015-09-dynamodb | - | - | - | - | - | - | - | - |
| aws-2023-06-lambda | 1 | - | 1 | 1 | - | 1 | 1 | 1 |
| cf-2025-11-18 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| cf-2025-12-05 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| cf-2025-06-12-workers-kv | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| cf-2025-07-14-1111 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| cf-2019-07-02-regex | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| cf-2022-06-21 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 2 |
| cf-2023-11-02-control-plane | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| crowdstrike-2024-07-19 | - | - | - | - | - | - | - | - |
| datadog-2023-03-08 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| github-2018-10-21 | - | - | 1 | 1 | 1 | 1 | 1 | 1 |
| gcp-2025-06-12 | 1 | - | 1 | 1 | - | 1 | 1 | 1 |
| fastly-2021-06-08 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| slack-2021-01-04 | 1 | - | 1 | 1 | - | 1 | 1 | 1 |
| atlassian-2022-04-05 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| okta-2023-10-support-breach | 4 | - | 3 | 3 | - | 3 | 3 | 7 |
| circleci-2023-01-04 | 1 | 2 | 1 | 1 | 1 | 1 | 1 | 1 |
| codecov-2021-04-15 | - | 1 | 2 | 2 | 1 | - | 2 | 1 |
| github-2022-04-oauth-tokens | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| cve-2021-44228-log4shell | - | - | 9 | 10 | - | 6 | 9 | 3 |
| cve-2024-3094-xz | 8 | - | 9 | 9 | - | - | 9 | 6 |
| cve-2023-34362-moveit | 6 | - | - | - | - | - | - | - |
| cve-2024-6387-regresshion | - | - | - | - | - | - | - | - |
| cve-2023-4966-citrix-bleed | - | - | - | - | - | - | - | - |
| cve-2014-0160-heartbleed | - | - | - | - | - | - | - | - |

S1 = lite / keyword. S2 = lite / keyword + dates. S3 = auto / natural language. S4 = auto / NL + objective. S5 = auto / NL + dates. S6 = auto / official prefix + objective. S7 = auto / NL + objective + schema. S8 = deep / NL + objective + schema. 

## Three runs, 2026-11-29

The table above is the first run. Two more ran about 16 hours later; all three raw reports are in
[`runs/`](runs/). Means are over the three runs.

| Strategy | Recall@10 hits per run | Mean recall | Mean precision | $/query |
|---|---|---|---|---|
| lite / keyword | 20, 20, 20 | 67% | 92% | $0.004 |
| lite / keyword + dates | 13, 13, 13 | 43% | 97% | $0.004 |
| auto / natural language | 23, 21, 21 | 72% | 89% | $0.007 |
| auto / NL + objective | 23, 21, 21 | 72% | 89% | $0.007 |
| auto / NL + dates | 15, 15, 15 | 50% | 97% | $0.007 |
| auto / official prefix + objective | 21, 22, 22 | 71% | 90% | $0.007 |
| auto / NL + objective + schema | 23, 21, 21 | 72% | 89% | $0.007 |
| deep / NL + objective + schema | 23, 22, 22 | 74% | 91% | $0.012 |

## Findings

Written by hand after the three runs (720 calls, $4.95). An earlier run on 2026-11-28 is compared in finding 6.

1. **`deep` isn't worth it for recall.** It averaged 74% against 72% for `auto`, two more hits across three runs,
   at $0.012 per query against $0.007 and p50 latency of 1.8–2.5s. Use `deep` when one search can't fill the
   schema.
2. **Hard date filters cost more recall than they bought in precision, in every run.** Adding
   `startPublishedDate`/`endPublishedDate` dropped `lite` from 67% to 43% and `auto` from 72% to 50% (means), while
   precision rose from about 90% to 97%. Three of the hits each strategy lost, every run, were AWS postmortems. The
   AWS pages checked with `/contents` have no `publishedDate`, so a hard date window silently drops the most
   authoritative source. Filter on the extracted incident date instead (`scout.InWindow` does this).
3. **Neither `objective` nor the "official page" prefix moved these queries.** S3 and S4 had the same recall in all
   three runs. The prefix (S6) averaged 71% against 72%: it lost two incidents in the first run and gained one in
   the other two, which is noise (finding 6). The natural-language query already asks for "official postmortem,
   status page report, or advisory", so neither had much to add.
4. **`lite` with a plain keyword query is the cheap, stable default.** It found the same 20/30 in every run (67%)
   against a mean of 72% for `auto`: 93% of `auto`'s recall at 57% of the price, with a p95 of 0.4s. `auto` found
   AWS December 2021, GitHub October 2018, and Log4j in every run where `lite` didn't; `lite` found MOVEit and xz,
   which `auto` mostly missed. For a high-volume watch loop, where a real incident shows up on many pages, `lite`
   is the right default. Use `auto` when one search has to find the canonical source or fill `outputSchema`.
5. **Most remaining misses are about what counts as canonical, not about retrieval.** For most CVEs, Exa ranked
   CISA alerts, vendor advisories, and news above NVD. NVD reached the top 10 for Log4j under `auto` and `deep` in
   every run, at ranks 2–10. For CrowdStrike it returned the company's own RCA and preliminary review instead of the
   remediation hub in the golden set, and for AWS October 2025 it returned the `/cn/` locale mirror. The golden set
   was not widened after seeing results.
6. **Results move between runs, so small gaps are noise.** On the same day, `lite` and both date-filtered strategies
   returned the same hits every run, while unfiltered `auto` and `deep` moved by one or two incidents (Codecov, xz).
   Across days the swing was larger: the 2026-11-28 run gave `auto` 63% and `lite` 60%. One of the four incidents
   that flipped was a harness fix (the scorer now ignores tracking parameters, so the Google Cloud status page with
   `?authuser=1` counts); the other three came from changes in what Exa returned. Treat gaps of one or two incidents
   between `auto` variants as noise; the `lite`-versus-`auto` gap and the date-filter cost held in every run.
   2026-11-28 recall: `lite` 60%, `lite` + dates 43%, `auto` 63%, `auto` + dates 50%, official prefix 63%,
   `deep` 67%.

**Limits.**
- Start-date accuracy (27–28/30 for `auto`, 30/30 for `deep`) is inflated, because every eval query includes the
  incident date.
- Precision is a keyword-and-date rubric, not human judgment.
- The eval ran on the live web, not pinned with Snapshot (finding 6).
