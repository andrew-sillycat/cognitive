package factory

import (
	"sync"

	platformcard "dintal.io/harvest/platform/card"
)

// MemAIWorkbenchStore 是熔炉坊的内存会话存储（FDE 设计态演示，无持久化需求）。
//
// 只保存会话骨架、卡片流、上传文档、候选提案与上下文加载项——确认提案只在内存改状态，
// 绝不触达本体主线（契约 Acceptance A12）。中大规格的持久化由 owning context 在 Phase 2 落地。
type MemAIWorkbenchStore struct {
	mu        sync.Mutex
	sessions  map[string]*workbenchSessionState
	proposals map[string]*workbenchProposal // proposalID → 候选 + 状态（全局索引）
}

// workbenchSessionState 单会话内存状态。
type workbenchSessionState struct {
	session     *WorkbenchSession
	cards       []platformcard.Card
	docs        map[string]*WorkbenchDocument
	context     map[string][]ContextLoadItem // category → items
	loadedID    map[string]string            // ref_id → category（卸载时定位分类）
	proposalIDs []string                     // 本会话产出的 proposal id（统计 pending 数用）
}

// workbenchProposal proposal 状态与候选——以全局 id 索引（confirm 接口只给 proposal_id）。
type workbenchProposal struct {
	candidates []MetricCandidate
	status     string // pending | confirmed | rejected
}

// NewMemAIWorkbenchStore 构造并 seed 一个 default 会话（兼容历史 GetCards 五卡视图）。
func NewMemAIWorkbenchStore() *MemAIWorkbenchStore {
	s := &MemAIWorkbenchStore{
		sessions:  map[string]*workbenchSessionState{},
		proposals: map[string]*workbenchProposal{},
	}
	seed := seedDefaultSession()
	st := &workbenchSessionState{
		session:  seed,
		cards:    seedDefaultCards(),
		docs:     map[string]*WorkbenchDocument{},
		context:  map[string][]ContextLoadItem{},
		loadedID: map[string]string{},
	}
	s.sessions[seed.SessionID] = st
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

// PutProposal 打包候选成 proposal（pending）。
func (s *MemAIWorkbenchStore) PutProposal(sessionID, proposalID string, candidates []MetricCandidate) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.proposals[proposalID] = &workbenchProposal{candidates: candidates, status: "pending"}
	if st, ok := s.sessions[sessionID]; ok {
		st.proposalIDs = append(st.proposalIDs, proposalID)
	}
}

// GetProposal 返回候选 + 状态；ok=false 表示不存在。
func (s *MemAIWorkbenchStore) GetProposal(proposalID string) ([]MetricCandidate, string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.proposals[proposalID]
	if !ok {
		return nil, "", false
	}
	out := make([]MetricCandidate, len(p.candidates))
	copy(out, p.candidates)
	return out, p.status, true
}

// SetProposalStatus 翻转提案状态。
func (s *MemAIWorkbenchStore) SetProposalStatus(proposalID, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.proposals[proposalID]
	if !ok {
		return ErrWorkbenchNotFound
	}
	p.status = status
	return nil
}

// PendingProposalCount 返回会话内仍 pending 的提案数。
func (s *MemAIWorkbenchStore) PendingProposalCount(sessionID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.sessions[sessionID]
	if !ok {
		return 0
	}
	n := 0
	for _, pid := range st.proposalIDs {
		if p, ok := s.proposals[pid]; ok && p.status == "pending" {
			n++
		}
	}
	return n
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

// seedDefaultSession 构造演示会话（契约形态，scenario=ontology_modeling）。
func seedDefaultSession() *WorkbenchSession {
	return &WorkbenchSession{
		SessionID:      "default",
		Scenario:       ScenarioOntologyModeling,
		Title:          "默认建模会话",
		Status:         "active",
		OpeningMessage: scenarioOpening(ScenarioOntologyModeling),
		ToolScope:      scenarioToolScope(ScenarioOntologyModeling),
		Context:        WorkbenchSessionCtx{Loaded: []WorkbenchCtxSummary{}},
		Stats:          WorkbenchStats{Cards: 5, Tokens: 1800},
		CreatedAt:      nowRFC3339(),
	}
}

// seedDefaultCards 默认会话的五类能力卡（兼容历史 Data Binding 五卡视图）。
func seedDefaultCards() []platformcard.Card {
	return []platformcard.Card{
		dataAccessCard(),
		scanResultCard(),
		changeProposalCard(),
		dryRunCard(nil),
		publishCheckCard(),
	}
}
