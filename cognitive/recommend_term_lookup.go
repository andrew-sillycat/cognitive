package cognitive

import "dintal.io/harvest/aip/recommend"

// NewVocabTermLookup is a compatibility constructor. The glossary adapter
// belongs to AIP recommendation; Cognitive keeps only the old entry point.
func NewVocabTermLookup(vocab *VocabularyService) recommend.TermLookup {
	return recommend.NewVocabularyTermLookup(vocab)
}
