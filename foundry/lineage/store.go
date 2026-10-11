package lineage

import (
	"context"
	"fmt"
	"sync"
)

type Store interface {
	AppendTrace(ctx context.Context, record TraceRecord) error
	AppendEdge(ctx context.Context, edge LineageEdge) error
	AppendAudit(ctx context.Context, log AuditLog) error
	UpsertFinding(ctx context.Context, finding LineageHealthFinding) error
	GetFinding(ctx context.Context, findingID string) (LineageHealthFinding, error)
	ListFindings(ctx context.Context, filter FindingFilter) ([]LineageHealthFinding, error)
	ListEdgesByRef(ctx context.Context, ref ObjectRef) ([]LineageEdge, error)
	ListTracesByRef(ctx context.Context, ref ObjectRef) ([]TraceRecord, error)
	ListAuditsByRef(ctx context.Context, ref ObjectRef) ([]AuditLog, error)
}

type MemoryStore struct {
	mu       sync.RWMutex
	traces   []TraceRecord
	edges    []LineageEdge
	audits   []AuditLog
	findings map[string]LineageHealthFinding
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{findings: make(map[string]LineageHealthFinding)}
}

func (s *MemoryStore) AppendTrace(_ context.Context, record TraceRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.traces = append(s.traces, record)
	return nil
}

func (s *MemoryStore) AppendEdge(_ context.Context, edge LineageEdge) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.edges = append(s.edges, edge)
	return nil
}

func (s *MemoryStore) AppendAudit(_ context.Context, log AuditLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audits = append(s.audits, log)
	return nil
}

func (s *MemoryStore) UpsertFinding(_ context.Context, finding LineageHealthFinding) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.findings[finding.FindingID] = finding
	return nil
}

func (s *MemoryStore) GetFinding(_ context.Context, findingID string) (LineageHealthFinding, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	finding, ok := s.findings[findingID]
	if !ok {
		return LineageHealthFinding{}, fmt.Errorf("finding %s not found", findingID)
	}
	return finding, nil
}

func (s *MemoryStore) ListFindings(_ context.Context, filter FindingFilter) ([]LineageHealthFinding, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]LineageHealthFinding, 0, len(s.findings))
	for _, finding := range s.findings {
		if filter.TenantID != "" && finding.TenantID != filter.TenantID {
			continue
		}
		if filter.FindingType != "" && finding.FindingType != filter.FindingType {
			continue
		}
		if filter.Status != "" && finding.Status != filter.Status {
			continue
		}
		if filter.TargetRef.RefType != "" && !sameRef(finding.TargetRef, filter.TargetRef) {
			continue
		}
		out = append(out, finding)
	}
	return out, nil
}

func (s *MemoryStore) ListEdgesByRef(_ context.Context, ref ObjectRef) ([]LineageEdge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []LineageEdge
	for _, edge := range s.edges {
		if sameRef(edge.FromRef, ref) || sameRef(edge.ToRef, ref) {
			out = append(out, edge)
		}
	}
	return out, nil
}

func (s *MemoryStore) ListTracesByRef(_ context.Context, ref ObjectRef) ([]TraceRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []TraceRecord
	for _, trace := range s.traces {
		if traceReferences(trace, ref) {
			out = append(out, trace)
		}
	}
	return out, nil
}

func (s *MemoryStore) ListAuditsByRef(_ context.Context, ref ObjectRef) ([]AuditLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []AuditLog
	for _, audit := range s.audits {
		if sameRef(audit.TargetRef, ref) {
			out = append(out, audit)
		}
	}
	return out, nil
}

func traceReferences(trace TraceRecord, ref ObjectRef) bool {
	if sameRef(trace.Subject, ref) {
		return true
	}
	for _, input := range trace.InputRefs {
		if sameRef(input, ref) {
			return true
		}
	}
	for _, output := range trace.OutputRefs {
		if sameRef(output, ref) {
			return true
		}
	}
	for _, evidence := range trace.EvidenceRefs {
		if sameRef(evidence, ref) {
			return true
		}
	}
	return false
}

func sameRef(a, b ObjectRef) bool {
	return a.RefType == b.RefType && a.RefID == b.RefID && a.PropertyPath == b.PropertyPath
}
