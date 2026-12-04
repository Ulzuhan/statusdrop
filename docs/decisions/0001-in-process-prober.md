# ADR 0001: in-process prober, single writer

- Status: accepted
- Date: 2026-09-10

## Context

A status monitor needs periodic probing without Redis/cron sidecars.

## Decision

One goroutine ticker inside the API process. SQLite is the only state.
Checks table is raw for `RETENTION_DAYS`, then `day_rollup` only.

## Consequences

+ Cero dependencias, backup es un fichero.
- Single-node (como Reed): un proceso por DB. Probes desde un solo punto —
  documentado, no es multi-region.
