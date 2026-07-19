# Cognitive Document Providers

This directory contains isolated local runtimes and stable adapters for the
document Pipeline. The Go backend depends on the adapter JSON contract, not on
MinerU or PaddleOCR package internals.

## Commands

```bash
doc-providers/mineru/run health
doc-providers/paddleocr/run health
doc-providers/schema-extractor/run health

doc-providers/mineru/run parse \
  --input /path/to/report.pdf \
  --output doc-providers/output/smoke \
  --method auto \
  --backend pipeline \
  --lang ch \
  --max-pages 1
```

`mineru/run parse` emits one JSON object containing normalized `blocks` with
page, block, character range, provider version and OCR state. `paddleocr/run
ocr` accepts a JSON request on stdin with base64 encoded images and emits text,
confidence and bounding boxes. MinerU image evidence carries its SHA-256 digest;
the backend removes the temporary base64 payload after the OCR decision while
retaining the digest and provider versions for lineage.

`schema-extractor/run extract` accepts the published target Schema, immutable
document context and bounded evidence chunks on stdin. The local profile emits
only candidates for `indicator-fact`, `industry-performance`,
`analysis-claim` and `evidence`; it has no network or write path. Target
binding, confidence gates, Schema validation, review selection digest and the
final write grant remain in the Go runtime.

The default path is evidence-efficient: MinerU text/table structure remains the
primary projection and PaddleOCR runs only for blocks marked as missing image
text. Setting the `document.ocr@1` field `only_if_needed=false` runs PaddleOCR
as a verification projection for every available image without overwriting a
table structure already recovered by MinerU.

All model and temporary caches are redirected under `doc-providers/.cache/` so
the provider never relies on a writable user home directory. The two virtual
environments remain isolated.

## Backend configuration

The server auto-detects the local wrappers when launched from the repository
root or `cognitive-backend`. Production deployments should set explicit paths:

```bash
export HARVEST_DOCUMENT_PARSER_COMMAND=/absolute/path/doc-providers/mineru/run
export HARVEST_DOCUMENT_OCR_COMMAND=/absolute/path/doc-providers/paddleocr/run
export HARVEST_DOCUMENT_EXTRACTOR=command
export HARVEST_DOCUMENT_EXTRACTOR_COMMAND=/absolute/path/doc-providers/schema-extractor/run
export HARVEST_DOCUMENT_PROVIDER_WORKDIR=/secure/runtime/document-providers
```

The first real MinerU/PaddleOCR inference may download model files. Health
checks only verify the installed runtime and do not claim that model inference
has completed.

## Verified local baseline

Verified on 2026-07-19 with Python 3.11:

- MinerU 3.4.4
- PaddlePaddle 3.3.1
- PaddleOCR 3.7.0 / PaddleX 3.7.2
- CPU execution with PaddleX models in `doc-providers/.cache/paddlex`

The controlled regression used an existing 25-page economic-analysis PDF and
normalized 88 blocks (14 headings, 63 paragraphs and 11 tables). Twelve blocks
carried image evidence with SHA-256 digests; one chart without recovered body
text was routed to OCR. The existing PaddleOCR image result contained 39 text
lines with mean confidence 0.9658. Runtime outputs remain local under `output/`
and are intentionally excluded from version control.
