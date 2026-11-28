# Retrieval eval: 30 incidents x 8 strategies

Generated 2026-11-28 13:37 UTC by `outage-scout eval`. Live web, not pinned with Exa Snapshot (not on the Starter plan), so pages that moved or were re-dated since the incident count against recall.

| Strategy | Recall@10 | MRR | Precision@10 | Start date ±1d | p50 | p95 | $/query | Errors |
|---|---|---|---|---|---|---|---|---|
| lite / keyword | 18/30 (60%) | 0.55 | 92% | n/a | 0.3s | 0.4s | $0.0040 | 0 |
| lite / keyword + dates | 13/30 (43%) | 0.42 | 97% | n/a | 0.3s | 0.4s | $0.0040 | 0 |
| auto / natural language | 19/30 (63%) | 0.61 | 89% | n/a | 0.3s | 2.7s | $0.0070 | 0 |
| auto / NL + objective | 19/30 (63%) | 0.61 | 89% | n/a | 0.3s | 2.2s | $0.0070 | 0 |
| auto / NL + dates | 15/30 (50%) | 0.50 | 97% | n/a | 1.7s | 2.9s | $0.0070 | 0 |
| auto / official prefix + objective | 19/30 (63%) | 0.58 | 90% | n/a | 0.3s | 2.3s | $0.0070 | 0 |
| auto / NL + objective + schema | 19/30 (63%) | 0.61 | 89% | 29/30 | 1.1s | 1.3s | $0.0070 | 0 |
| deep / NL + objective + schema | 20/30 (67%) | 0.60 | 91% | 30/30 | 1.9s | 3.0s | $0.0120 | 0 |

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
| cf-2022-06-21 | 1 | 1 | 1 | 1 | 1 | 2 | 1 | 2 |
| cf-2023-11-02-control-plane | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| crowdstrike-2024-07-19 | - | - | - | - | - | - | - | - |
| datadog-2023-03-08 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| github-2018-10-21 | - | - | 1 | 1 | 1 | 1 | 1 | 1 |
| gcp-2025-06-12 | - | - | - | - | - | - | - | - |
| fastly-2021-06-08 | 1 | 1 | 1 | 1 | 1 | 2 | 1 | 1 |
| slack-2021-01-04 | 1 | - | 1 | 1 | - | 1 | 1 | 1 |
| atlassian-2022-04-05 | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 3 |
| okta-2023-10-support-breach | 4 | - | 3 | 3 | - | 3 | 3 | 8 |
| circleci-2023-01-04 | 1 | 2 | 1 | 1 | 1 | 1 | 1 | 1 |
| codecov-2021-04-15 | - | 1 | - | - | 1 | - | - | 1 |
| github-2022-04-oauth-tokens | 1 | 1 | 1 | 1 | 1 | 1 | 1 | 1 |
| cve-2021-44228-log4shell | - | - | - | - | - | - | - | - |
| cve-2024-3094-xz | - | - | - | - | - | - | - | - |
| cve-2023-34362-moveit | 7 | - | - | - | - | - | - | - |
| cve-2024-6387-regresshion | - | - | - | - | - | - | - | - |
| cve-2023-4966-citrix-bleed | - | - | - | - | - | - | - | - |
| cve-2014-0160-heartbleed | - | - | - | - | - | - | - | - |

S1 = lite / keyword. S2 = lite / keyword + dates. S3 = auto / natural language. S4 = auto / NL + objective. S5 = auto / NL + dates. S6 = auto / official prefix + objective. S7 = auto / NL + objective + schema. S8 = deep / NL + objective + schema. 

## Findings

Written by hand after the run on 2026-11-28 (240 calls, $1.65 total).

1. **`deep` bought one incident for 1.7x the price.** It found 20/30 canonical sources against 19/30 for every `auto`
   variant. The extra hit was Codecov. It cost $0.012 per query against $0.007, and p50 latency was 1.9s against
   0.3s. For a watch loop that is not worth it. Use `deep` when one search can't fill the schema.
2. **Hard date filters cost more recall than they bought in precision.** Adding `startPublishedDate`/`endPublishedDate`
   dropped `lite` from 60% to 43% recall and `auto` from 63% to 50%, while precision rose from about 90% to 97%.
   Three of the six incidents `lite` lost were AWS postmortems. The AWS pages checked with `/contents` have no
   `publishedDate`, so a hard date window silently drops the most authoritative source. Filter on the extracted
   incident date instead (`scout.InWindow` does this).
3. **`objective` and the "official page" prefix didn't move these queries.** S3 and S4 have identical ranks on all 30
   incidents. The prefix (S6) matched their recall with a slightly lower MRR (0.58 vs 0.61). The natural-language
   query already asks for "official postmortem, status page report, or advisory", so there was little left for
   either one to add here. They may matter more for vaguer agent-written queries.
4. **`lite` with a plain keyword query is the best default for high-volume watching.** It got 60% recall against 63%
   for `auto`, at 57% of the price and a p95 of 0.4s against 2.7s. Use `auto` only when the request needs
   `outputSchema`.
5. **Most misses are about what counts as canonical, not about retrieval.** For CVEs, Exa ranked CISA alerts, the
   Apache advisory, and vendor bulletins above NVD, so NVD hit once in 48 tries. For CrowdStrike it returned the
   company's own RCA and preliminary review instead of the remediation hub in the golden set. For Google Cloud it
   returned the right status page with a tracking parameter (`?authuser=1`), and for AWS October 2025 it returned
   the `/cn/` locale mirror. The harness now ignores tracking parameters (it changed after this run, so the Google
   Cloud row still shows misses). The golden set was not widened after seeing results.

**Limits.**
- Start-date accuracy (29/30 for `auto`, 30/30 for `deep`) is inflated, because every eval query includes the
  incident date.
- Precision is a keyword-and-date rubric, not human judgment.
- The eval ran on the live web, not pinned with Snapshot.
