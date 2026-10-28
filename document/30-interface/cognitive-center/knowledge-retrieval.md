# Knowledge Retrieval API

> Context: Knowledge Retrieval
> Owns: terminology explanation, policy/manual/document retrieval, citations from KM/RAG
> Code: `dintal-harvest/km/client.go`, future `dintal-km` retrieval proxy

## Principles

- Harvest must call `dintal-km`, not RAGFlow/de-rag directly.
- RAG explains terminology, policies, manuals, and document passages.
- RAG does not define or execute business rules. Rules live in Ontology Model / modelcheck.
- Retrieval results may supplement reasoning answers as citations but cannot override registry facts or rule outcomes.

## POST /api/cognitive/knowledge/retrieve

Retrieve chunks from the configured KM/RAG corpus.

**Request**

```json
{
  "query": "复核记录是什么意思",
  "kb_ids": ["kb-ducha-glossary"],
  "top_k": 5,
  "scope": "glossary"
}
```

**Response 200**

```json
{
  "query": "复核记录是什么意思",
  "chunks": [
    {
      "content": "复核记录是指业务审核流程中形成的复核过程记录……",
      "doc_name": "check_record.md",
      "doc_id": "doc-001",
      "chunk_id": "chunk-001",
      "score": 0.86,
      "source": "dintal-km"
    }
  ],
  "total": 1
}
```

## GET /api/cognitive/knowledge/glossary/{term}

Return glossary definition for a term. Backend may resolve ontology-linked terms first, then retrieve explanatory text from KM.

## POST /api/cognitive/knowledge/glossary/sync

Sync ontology terms into the glossary corpus for explanation use.

## Required Upstream KM Proxy

`dintal-km` should expose a controlled retrieval API, for example:

```http
POST /KM/rag/retrieval
```

Harvest `km.Client.Retrieval()` should call that proxy. Current direct call to `/v1/de/retrieval_v2` is a backend gap.

**Implementation status:** upload/status exists through dintal-km; retrieval currently direct-to-de-rag in harvest and must be corrected.
