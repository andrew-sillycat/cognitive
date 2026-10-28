# Evaluation datasets

Place de-identified dialogue, CDC, business-pull and manual-card samples here.
Each sample should reference an immutable `DatasetManifest` revision and never include
production secrets. The registry and SQLite metadata adapter live in
`eval/dataset_registry.py`; raw samples remain outside the generated Context Engine
artifact.

Recommended manifest fields:

```text
dataset_id / revision / kind / status
source_refs / splits / schema / content_digest
parent_revision / redaction / labels / generator_version
```

Use `draft → validated → sealed → released` for a test dataset. Content changes create a
new revision instead of overwriting a sealed one.
