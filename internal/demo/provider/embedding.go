package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sort"
	"time"
)

// EmbeddingClient 实现 intent.EmbeddingMatcher，调用 OpenAI 兼容 /v1/embeddings
type EmbeddingClient struct {
	baseURL string
	apiKey  string
	model   string
	client  *http.Client
}

func NewEmbeddingClient(cfg EmbeddingConfig) *EmbeddingClient {
	return &EmbeddingClient{
		baseURL: cfg.BaseURL,
		apiKey:  cfg.APIKey,
		model:   cfg.Model,
		client:  &http.Client{Timeout: 8 * time.Second},
	}
}

func (e *EmbeddingClient) Match(query string, candidates []string) ([]string, []float64, error) {
	if len(candidates) == 0 {
		return nil, nil, nil
	}

	queryVec, err := e.Encode(query)
	if err != nil {
		return nil, nil, err
	}
	candVecs, err := e.EncodeBatch(candidates)
	if err != nil {
		return nil, nil, err
	}

	type scored struct {
		text  string
		score float64
	}
	var results []scored
	for i, cand := range candidates {
		score := cosine(queryVec, candVecs[i])
		results = append(results, scored{cand, score})
	}
	sort.Slice(results, func(i, j int) bool { return results[i].score > results[j].score })

	topN := 5
	if len(results) < topN {
		topN = len(results)
	}
	matches := make([]string, topN)
	scores := make([]float64, topN)
	for i := 0; i < topN; i++ {
		matches[i] = results[i].text
		scores[i] = results[i].score
	}
	return matches, scores, nil
}

// Encode 单条文本编码为向量
func (e *EmbeddingClient) Encode(text string) ([]float64, error) {
	vecs, err := e.embed([]string{text})
	if err != nil {
		return nil, err
	}
	if len(vecs) == 0 {
		return nil, fmt.Errorf("embedding: empty result")
	}
	return vecs[0], nil
}

// EncodeBatch 批量文本编码为向量
func (e *EmbeddingClient) EncodeBatch(texts []string) ([][]float64, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	return e.embed(texts)
}

func (e *EmbeddingClient) embed(inputs []string) ([][]float64, error) {
	body, _ := json.Marshal(map[string]any{
		"model": e.model,
		"input": inputs,
	})
	req, _ := http.NewRequest("POST", e.baseURL+"/embeddings", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.apiKey)

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("embedding request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("embedding: status %d", resp.StatusCode)
	}

	var result struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("embedding decode: %w", err)
	}

	vectors := make([][]float64, len(result.Data))
	for i, d := range result.Data {
		vectors[i] = d.Embedding
	}
	return vectors, nil
}

func cosine(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	denom := math.Sqrt(normA) * math.Sqrt(normB)
	if denom == 0 {
		return 0
	}
	return dot / denom
}
