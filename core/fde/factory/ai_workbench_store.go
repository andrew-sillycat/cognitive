package factory

import (
	"sync"

	platformcard "dintal.io/harvest/platform/card"
)

// MemAIWorkbenchStore 仅保存进程内的会话、卡片、材料和上下文。
type MemAIWorkbenchStore struct {
	mu       sync.Mutex
	sessions map[string]*workbenchSessionState
}

// workbenchSessionState 单会话内存状态。
type workbenchSessionState struct {
	session  *WorkbenchSession
	cards    []platformcard.Card
	docs     map[string]*WorkbenchDocument
	context  map[string][]ContextLoadItem // category → items
	loadedID map[string]string            // ref_id → category（卸载时定位分类）
}

func NewMemAIWorkbenchStore() *MemAIWorkbenchStore {
	s := &MemAIWorkbenchStore{sessions: map[string]*workbenchSessionState{}}
	// 旧客户端使用 default 读取当前模型，初始会话没有任何运行记录。
	s.PutSession(&WorkbenchSession{
		SessionID: "default", Scenario: ScenarioOntologyModeling, Title: "默认建模会话", Status: "active",
		OpeningMessage: scenarioOpening(ScenarioOntologyModeling), ToolScope: scenarioToolScope(ScenarioOntologyModeling),
		Context: WorkbenchSessionCtx{Loaded: []WorkbenchCtxSummary{}}, CreatedAt: nowRFC3339(),
	})
	return s
}

// PutSession 写入/覆盖会话状态（新建或更新）。
func (s *MemAIWorkbenchStore) PutSession(sess *WorkbenchSession) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.sessions[sess.SessionID]
	if !ok {
		st = &workbenchSessionState{
			docs:     map[string]*WorkbenchDocument{},
			context:  map[string][]ContextLoadItem{},
			loadedID: map[string]string{},
		}
		s.sessions[sess.SessionID] = st
	}
	st.session = sess
}

// GetSession 返回会话浅拷贝；ok=false 表示不存在。
func (s *MemAIWorkbenchStore) GetSession(id string) (*WorkbenchSession, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.sessions[id]
	if !ok {
		return nil, false
	}
	clone := *st.session
	return &clone, true
}

// AppendCard 追加一张卡到会话流。
func (s *MemAIWorkbenchStore) AppendCard(id string, card platformcard.Card) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.sessions[id]
	if !ok {
		return
	}
	st.cards = append(st.cards, card)
}

// Cards 返回会话卡片流副本。
func (s *MemAIWorkbenchStore) Cards(id string) []platformcard.Card {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.sessions[id]
	if !ok {
		return []platformcard.Card{}
	}
	out := make([]platformcard.Card, len(st.cards))
	copy(out, st.cards)
	return out
}

// CardCount 返回会话卡片数。
func (s *MemAIWorkbenchStore) CardCount(id string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.sessions[id]
	if !ok {
		return 0
	}
	return len(st.cards)
}

// PutDocument 存入上传文档。
func (s *MemAIWorkbenchStore) PutDocument(sessionID string, doc *WorkbenchDocument) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.sessions[sessionID]
	if !ok {
		return
	}
	st.docs[doc.DocumentID] = doc
}

// GetDocument 取上传文档。
func (s *MemAIWorkbenchStore) GetDocument(sessionID, docID string) (*WorkbenchDocument, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.sessions[sessionID]
	if !ok {
		return nil, false
	}
	doc, ok := st.docs[docID]
	return doc, ok
}

// LoadContext 加载一个上下文项到指定分类。
func (s *MemAIWorkbenchStore) LoadContext(sessionID, category, refID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.sessions[sessionID]
	if !ok {
		return
	}
	// 去重
	for _, it := range st.context[category] {
		if it.ID == refID {
			return
		}
	}
	st.context[category] = append(st.context[category], ContextLoadItem{ID: refID, Label: refID})
	st.loadedID[refID] = category
}

// UnloadContext 卸载一个上下文项（按 ref_id 定位分类）。
func (s *MemAIWorkbenchStore) UnloadContext(sessionID, refID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.sessions[sessionID]
	if !ok {
		return
	}
	category, ok := st.loadedID[refID]
	if !ok {
		return
	}
	items := st.context[category]
	kept := items[:0]
	for _, it := range items {
		if it.ID != refID {
			kept = append(kept, it)
		}
	}
	st.context[category] = kept
	delete(st.loadedID, refID)
}

// ContextItems 返回会话各分类已加载项的副本。
func (s *MemAIWorkbenchStore) ContextItems(sessionID string) map[string][]ContextLoadItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string][]ContextLoadItem{}
	st, ok := s.sessions[sessionID]
	if !ok {
		return out
	}
	for k, v := range st.context {
		cp := make([]ContextLoadItem, len(v))
		copy(cp, v)
		out[k] = cp
	}
	return out
}
