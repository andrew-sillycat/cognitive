package datasupply

import (
	"context"
	"fmt"
	"sync"
)

// MemDataSupplyStore 内存实现。
type MemDataSupplyStore struct {
	mu          sync.RWMutex
	records     map[string]*DataSourceRecord
	permissions map[string][]*DataSourcePermission
}

func NewMemDataSupplyStore() *MemDataSupplyStore { return NewEmptyMemDataSupplyStore() }

func NewEmptyMemDataSupplyStore() *MemDataSupplyStore {
	return &MemDataSupplyStore{
		records:     make(map[string]*DataSourceRecord),
		permissions: make(map[string][]*DataSourcePermission),
	}
}

func (s *MemDataSupplyStore) ListAll(_ context.Context) ([]*DataSourceRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*DataSourceRecord, 0, len(s.records))
	for _, r := range s.records {
		out = append(out, r)
	}
	return out, nil
}

func (s *MemDataSupplyStore) GetByID(_ context.Context, id string) (*DataSourceRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.records[id], nil
}

func (s *MemDataSupplyStore) Create(_ context.Context, rec *DataSourceRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.records[rec.ID]; exists {
		return fmt.Errorf("datasource %q already exists", rec.ID)
	}
	s.records[rec.ID] = rec
	return nil
}

func (s *MemDataSupplyStore) Update(_ context.Context, rec *DataSourceRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.records[rec.ID]; !exists {
		return fmt.Errorf("datasource %q not found", rec.ID)
	}
	s.records[rec.ID] = rec
	return nil
}

func (s *MemDataSupplyStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.records, id)
	delete(s.permissions, id)
	return nil
}

func (s *MemDataSupplyStore) UpdateStatus(_ context.Context, id, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rec, ok := s.records[id]; ok {
		rec.Status = status
	}
	return nil
}

func (s *MemDataSupplyStore) UpdateSchema(_ context.Context, id string, objects []DataSourceObject) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rec, ok := s.records[id]; ok {
		rec.Objects = objects
	}
	return nil
}

func (s *MemDataSupplyStore) ListPermissions(_ context.Context, id string) ([]*DataSourcePermission, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.permissions[id], nil
}
