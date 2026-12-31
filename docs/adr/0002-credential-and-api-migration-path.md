# Migrate credentials and the GoDaddy API across major versions

Status: Domains v3 migration and deprecated setting removals implemented for 2.0.0. Live DNS verification pending.

GoDaddy now prefers a Personal Access Token (PAT) and has deprecated the Classic
Developer Key for the Domains API, while the v1 DNS endpoints used by 1.x
accept both. Version 1.x therefore stays on the v1 endpoints and accepts either
credential (a PAT wins when both are set), so existing users can upgrade
without changing their configuration. Version 2.0.0 drops the Classic Developer
Key and moves to the v3 Domains API, which only accepts a PAT.

## Consequences

- In 1.x the Classic Developer Key, `CRON_TIME`, the `alpine` image tag and the
  `PublicIP` hook variable are Deprecated Settings: they keep working and log or
  document a warning.
- 2.0.0 removes all of them. v3 replaces records by record ID, so the GoDaddy
  client looks up the record before writing. Only an empty result permits
  creation. An ambiguous or failed lookup stops the update to avoid creating
  duplicates or overwriting an unrelated record.

## Considered Options

- Using v3 for PATs and v1 for Classic Developer Keys in 1.x was rejected: it
  doubles the API code paths for a transition that 2.0.0 completes anyway.
