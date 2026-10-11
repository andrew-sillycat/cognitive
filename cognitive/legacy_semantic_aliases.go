package cognitive

import (
	"dintal.io/harvest/foundry/glossary"
	"dintal.io/harvest/foundry/snapshot"
	platformerrors "dintal.io/harvest/platform/errors"
)

// 兼容层：术语、同义词、字典和分类已经归属 foundry/glossary。
// 旧 HTTP 装配仍从 cognitive 引用这些名称，先保留别名，避免一次性改动所有调用方。
type SourceGlossaryService = glossary.SourceGlossaryService
type SourceTerm = glossary.SourceTerm
type SourceTermFilter = glossary.SourceTermFilter
type SourceTermStore = glossary.SourceTermStore
type GlossaryStatsResponse = glossary.GlossaryStatsResponse
type GlossaryTermListResponse = glossary.GlossaryTermListResponse
type Synonym = glossary.Synonym
type SynonymStore = glossary.SynonymStore
type SynonymItem = glossary.SynonymItem
type SynonymListResponse = glossary.SynonymListResponse
type Dictionary = glossary.Dictionary
type DictionaryEntry = glossary.DictionaryEntry
type DictionaryStore = glossary.DictionaryStore
type DictionaryItem = glossary.DictionaryItem
type DictionaryListResponse = glossary.DictionaryListResponse
type DictEntryItem = glossary.DictEntryItem
type DictEntryListResponse = glossary.DictEntryListResponse
type CategoryNode = glossary.CategoryNode
type CategoryTreeResponse = glossary.CategoryTreeResponse
type TaxonomyNode = glossary.TaxonomyNode
type TaxonomyResponse = glossary.TaxonomyResponse
type ValidationError = platformerrors.ValidationError
type VocabularyService = glossary.VocabularyService
type TermStore = glossary.TermStore
type TermFilter = glossary.TermFilter
type GlossaryTerm = glossary.GlossaryTerm
type BusinessDomain = glossary.BusinessDomain
type BusinessDomainStore = glossary.BusinessDomainStore
type VocabularySummaryItem = glossary.VocabularySummaryItem
type VocabularySummaryResponse = glossary.VocabularySummaryResponse
type VocabularyResponse = glossary.VocabularyResponse
type DomainModelAliasEntity = glossary.DomainModelAliasEntity
type DomainModelAliasProperty = glossary.DomainModelAliasProperty
type SysMetaGlossaryItem = glossary.SysMetaGlossaryItem
type OperationKeyItem = glossary.OperationKeyItem
type TermListResponse = glossary.TermListResponse
type ChatPolisher = glossary.ChatPolisher
type PolishResponse = glossary.PolishResponse
type DomainListResponse = glossary.DomainListResponse

var NewMemSourceTermStore = glossary.NewMemSourceTermStore
var NewSQLiteSourceTermStore = glossary.NewSQLiteSourceTermStore
var NewMySQLSourceTermStore = glossary.NewMySQLSourceTermStore
var NewMemSynonymStore = glossary.NewMemSynonymStore
var NewMemDictionaryStore = glossary.NewMemDictionaryStore
var NewMemTermStore = glossary.NewMemTermStore
var NewMemBusinessDomainStore = glossary.NewMemBusinessDomainStore
var NewMySQLTermStore = glossary.NewMySQLTermStore
var NewMySQLBusinessDomainStore = glossary.NewMySQLBusinessDomainStore
var NewSQLiteTermStore = glossary.NewSQLiteTermStore
var NewSQLiteBusinessDomainStore = glossary.NewSQLiteBusinessDomainStore

// NewSourceGlossaryService keeps the old constructor signature while the
// implementation now depends on Foundry's snapshot contract.
func NewSourceGlossaryService(snap SnapshotProvider, store SourceTermStore, synonyms SynonymStore, dicts DictionaryStore) *SourceGlossaryService {
	return glossary.NewSourceGlossaryService(snapshot.Provider(snap), store, synonyms, dicts)
}

func NewVocabularyService(snap SnapshotProvider, terms TermStore, domains BusinessDomainStore, polisher ChatPolisher) *VocabularyService {
	return glossary.NewVocabularyService(snapshot.Provider(snap), terms, domains, polisher)
}

// Compile-time checks document the adapter boundary and prevent accidental
// drift while old callers still use cognitive aliases.
var _ SourceTermStore = (*glossary.MemSourceTermStore)(nil)
var _ SynonymStore = (*glossary.MemSynonymStore)(nil)
var _ DictionaryStore = (*glossary.MemDictionaryStore)(nil)
