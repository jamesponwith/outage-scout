# Incident digest: card-authorizations

## [HIGH] AWS DynamoDB: DynamoDB DNS failure in us-east-1

- Status: resolved, started 2025-10-20T06:48:00Z
- Affects us: yes

A DNS automation race left DynamoDB's regional endpoint with an empty record in us-east-1. Dependent AWS services failed for hours.

- [Summary of the Amazon DynamoDB Service Disruption in the Northern Virginia (US-EAST-1) Region](https://aws.amazon.com/message/101925/) (2025-10-23)

## [LOW] AWS DynamoDB: Elevated latency in eu-west-1

- Status: resolved, started 2025-10-21T14:02:00Z
- Affects us: no (different region)

Synthetic fixture incident in another region. Used to test the affects-manifest flag.

- [Elevated latency in eu-west-1](https://status.example.com/incidents/42) (2025-10-21)

