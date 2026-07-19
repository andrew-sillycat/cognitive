package ragflow

import (
	"context"
	"fmt"
	"net/http"

	"dintal.io/harvest/cognitive/km"
)

// Store 实现 km.KnowledgeStore，底层是 RAGFlow HTTP API。
// 它是唯一同时认识 km.EvidenceRecord 和 RAGFlow ID 的地方。
// 换 Provider 时只替换本包，调用方契约不变。
type Store struct {
	client   *Client
	bindings *BindingStore
}

func NewStore(baseURL, apiKey string, bindings *BindingStore) *Store {
	return &Store{client: NewClient(baseURL, apiKey), bindings: bindings}
}

func (s *Store) EnsureKnowledgeBase(ctx context.Context, kbID, name string) error {
	if ds, ok, err := s.bindings.GetDatasetMapping(ctx, kbID); err != nil {
		return err
	} else if ok && ds != "" {
		return nil
	}
	ds, err := s.client.CreateDataset(ctx, name, "naive")
	if err != nil {
		return fmt.Errorf("ragflow store: ensure kb: %w", err)
	}
	return s.bindings.PutDatasetMapping(ctx, kbID, ds.ID)
}

func (s *Store) UpsertEvidence(ctx context.Context, records []km.EvidenceRecord) (km.UpsertReceipt, error) {
	if len(records) == 0 {
		return km.UpsertReceipt{}, nil
	}
	kbID := records[0].KnowledgeBaseID
	dsID, ok, err := s.bindings.GetDatasetMapping(ctx, kbID)
	if err != nil {
		return km.UpsertReceipt{}, err
	}
	if !ok || dsID == "" {
		// Lazy-ensure: callers that go straight to UpsertEvidence (e.g. Pipeline sink
		// replay) still get a dataset created. Dataset name = kbID; it's a stable
		// business id, and EnsureKnowledgeBase will later no-op on the same mapping.
		ds, err := s.client.CreateDataset(ctx, kbID, "naive")
		if err != nil {
			return km.UpsertReceipt{}, fmt.Errorf("ragflow store: ensure kb: %w", err)
		}
		dsID = ds.ID
		if err := s.bindings.PutDatasetMapping(ctx, kbID, dsID); err != nil {
			return km.UpsertReceipt{}, err
		}
	}
	receipt := km.UpsertReceipt{}
	for _, rec := range records {
		if existing, found, err := s.bindings.GetByBusiness(ctx, kbID, rec.ChunkID); err != nil {
			return receipt, err
		} else if found && existing.ContentHash == rec.ContentHash {
			receipt.Skipped++
			receipt.ChunkIDs = append(receipt.ChunkIDs, rec.ChunkID)
			continue
		}
		docID, err := s.ensureDocument(ctx, dsID, rec)
		if err != nil {
			return receipt, err
		}
		chunk, err := s.client.AddChunk(ctx, dsID, docID, rec.Content, rec.ImportantKeywords)
		if err != nil {
			return receipt, fmt.Errorf("ragflow store: add chunk %s: %w", rec.ChunkID, err)
		}
		if err := s.bindings.Upsert(ctx, ChunkBinding{
			BusinessChunkID: rec.ChunkID, KnowledgeBaseID: kbID, DocumentID: rec.DocumentID,
			RAGFlowDatasetID: dsID, RAGFlowDocumentID: docID, RAGFlowChunkID: chunk.ID, ContentHash: rec.ContentHash,
		}); err != nil {
			return receipt, err
		}
		receipt.Accepted++
		receipt.ChunkIDs = append(receipt.ChunkIDs, rec.ChunkID)
	}
	return receipt, nil
}

func (s *Store) ensureDocument(ctx context.Context, dsID string, rec km.EvidenceRecord) (string, error) {
	if _, docID, err := s.bindings.GetDocumentMapping(ctx, rec.KnowledgeBaseID, rec.DocumentID); err != nil {
		return "", err
	} else if docID != "" {
		return docID, nil
	}
	doc, err := s.client.CreateEmptyDocument(ctx, dsID, rec.DocumentID)
	if err != nil {
		return "", fmt.Errorf("ragflow store: ensure document: %w", err)
	}
	if err := s.bindings.PutDocumentMapping(ctx, rec.KnowledgeBaseID, rec.DocumentID, dsID, doc.ID); err != nil {
		return "", err
	}
	return doc.ID, nil
}

func (s *Store) DeleteByDocument(ctx context.Context, kbID, documentID string) error {
	dsID, docID, err := s.bindings.GetDocumentMapping(ctx, kbID, documentID)
	if err != nil {
		return err
	}
	if dsID == "" || docID == "" {
		return nil
	}
	if err := s.client.DeleteChunks(ctx, dsID, docID, nil, true); err != nil {
		return fmt.Errorf("ragflow store: delete chunks: %w", err)
	}
	return nil
}

func (s *Store) Search(ctx context.Context, req km.SearchRequest) ([]km.EvidenceResult, error) {
	dsID, ok, err := s.bindings.GetDatasetMapping(ctx, req.KnowledgeBaseID)
	if err != nil {
		return nil, err
	}
	if !ok || dsID == "" {
		// Lazy-ensure: matches UpsertEvidence's contract — any caller that hits
		// Search before explicit EnsureKnowledgeBase still gets an empty dataset
		// mapped (and an empty result list back).
		ds, err := s.client.CreateDataset(ctx, req.KnowledgeBaseID, "naive")
		if err != nil {
			return nil, fmt.Errorf("ragflow store: ensure kb: %w", err)
		}
		dsID = ds.ID
		if err := s.bindings.PutDatasetMapping(ctx, req.KnowledgeBaseID, dsID); err != nil {
			return nil, err
		}
	}
	rr := RetrievalRequest{
		Question: req.Query, DatasetIDs: []string{dsID}, TopK: req.TopK, VectorWeight: req.VectorWeight, Keyword: true,
	}
	if rr.TopK == 0 {
		rr.TopK = 10
	}
	hits, err := s.client.Retrieval(ctx, rr)
	if err != nil {
		return nil, err
	}
	results := make([]km.EvidenceResult, 0, len(hits))
	for _, hit := range hits {
		// RAGFlow retrieval returns its internal chunk id. We must translate back to the
		// business chunk id via the binding table. If no binding exists (e.g. chunk was
		// deleted, or came from a different ingestion path), skip rather than leak the
		// provider id.
		b, found, err := s.bindings.GetByRAGFlowChunkID(ctx, req.KnowledgeBaseID, hit.ChunkID)
		if err != nil {
			return nil, err
		}
		if !found {
			continue
		}
		results = append(results, km.EvidenceResult{
			ChunkID:    b.BusinessChunkID,
			DocumentID: b.DocumentID,
			Content:    hit.Content,
			Score:      hit.Score,
			MatchedBy:  []string{"hybrid"},
			Citation: km.Citation{
				DocumentID: b.DocumentID,
			},
		})
	}
	return results, nil
}

func (s *Store) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.client.BaseURL+"/api/v1/datasets", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.client.APIKey)
	resp, err := s.client.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("ragflow health: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 500 {
		return fmt.Errorf("ragflow health: http %d", resp.StatusCode)
	}
	return nil
}

// 编译期断言：ragflow.Store 实现 km.KnowledgeStore。
var _ km.KnowledgeStore = (*Store)(nil)
