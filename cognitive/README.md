# Cognitive compatibility package

This package is a migration boundary, not a target architecture layer. New
domain code must be added to `foundry`, `aip`, `fde`, or `platform` according
to ownership. The package currently keeps aliases and composition adapters so
the command and HTTP transport can migrate incrementally without changing all
API contracts at once.

Moved implementations include:

- Foundry: assets, data supply, source coverage, glossary, OAG, snapshots,
  instance timelines, lineage services, lineage view projections, the
  business-map read projection, entity-workbench projection and analysis
  readiness views;
- AIP: ask, logic (dry-run/guard/engine/list), graph traversal, state
  machines, traces, functions, recommendations and clusters;
- Platform: model catalog, pagination, errors and transport.

Do not add a new business service here. When a remaining service is migrated,
leave a small `*_compat.go` alias only when an external caller still needs the
old symbol.
