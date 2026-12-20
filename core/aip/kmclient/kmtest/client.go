package kmtest

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	km "dintal.io/harvest/aip/kmclient"
)

// MockClient 仅供知识库用例使用
type MockClient struct {
	seq  atomic.Int64
	mu   sync.RWMutex
	docs map[string]string // docID -> content
}

func NewMockClient() *MockClient { return &MockClient{docs: make(map[string]string)} }

func (m *MockClient) UploadDocument(kbID, title string, content []byte, filename string) (string, error) {
	id := m.seq.Add(1)
	docID := fmt.Sprintf("mock-rag-doc-%d", id)
	m.mu.Lock()
	m.docs[docID] = string(content)
	m.mu.Unlock()
	fmt.Printf("  [mock-km] 上传文档: kb=%s, title=%s, file=%s → docID=%s\n", kbID, title, filename, docID)
	return docID, nil
}

func (m *MockClient) GetParseStatus(docID string) (int, int, error) {
	return 3, 100, nil
}

func (m *MockClient) Retrieval(question, kbID string, topK int) ([]km.RetrievalChunk, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var results []km.RetrievalChunk
	for docID, content := range m.docs {
		if strings.Contains(content, question) || containsAny(content, question) {
			results = append(results, km.RetrievalChunk{Content: content, DocName: docID, DocID: docID, Score: 0.8})
		}
	}
	if len(results) > topK {
		results = results[:topK]
	}
	return results, nil
}

func containsAny(content, question string) bool {
	runes := []rune(question)
	for i := 0; i < len(runes)-1; i++ {
		if strings.Contains(content, string(runes[i:i+2])) {
			return true
		}
	}
	return false
}
