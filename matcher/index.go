package matcher

import (
	"hesit-service/model"
)

// Index provides fast lookup of patterns by position and value
type Index struct {
	patterns []*model.Pattern
	index    [12]map[model.PositionValue][]int
}

// NewIndex creates a new index from a list of patterns
func NewIndex(patterns []*model.Pattern) *Index {
	idx := &Index{
		patterns: patterns,
		index:    [12]map[model.PositionValue][]int{},
	}
	
	for pos := 0; pos < 12; pos++ {
		idx.index[pos] = make(map[model.PositionValue][]int)
	}
	
	for patternIdx, pattern := range patterns {
		for pos := 0; pos < 12; pos++ {
			value := pattern.Positions[pos]
			idx.index[pos][value] = append(idx.index[pos][value], patternIdx)
		}
	}
	
	return idx
}

// FindMatchingPatterns finds all patterns that match the given partial pattern
func (idx *Index) FindMatchingPatterns(partial model.PartialPattern) []*model.Pattern {
	if len(partial) == 0 {
		return idx.patterns
	}
	
	var candidateIndices map[int]bool
	
	for pos, value := range partial {
		if pos < 0 || pos >= 12 {
			continue
		}
		
		indices := idx.index[pos][value]
		
		if candidateIndices == nil {
			candidateIndices = make(map[int]bool, len(indices))
			for _, patternIdx := range indices {
				candidateIndices[patternIdx] = true
			}
		} else {
			newCandidates := make(map[int]bool)
			for _, patternIdx := range indices {
				if candidateIndices[patternIdx] {
					newCandidates[patternIdx] = true
				}
			}
			candidateIndices = newCandidates
			
			if len(candidateIndices) == 0 {
				return []*model.Pattern{}
			}
		}
	}
	
	result := make([]*model.Pattern, 0, len(candidateIndices))
	for patternIdx := range candidateIndices {
		pattern := idx.patterns[patternIdx]
		if pattern.Matches(partial) {
			result = append(result, pattern)
		}
	}
	
	return result
}

// GetPattern returns a pattern by index
func (idx *Index) GetPattern(index int) *model.Pattern {
	if index < 0 || index >= len(idx.patterns) {
		return nil
	}
	return idx.patterns[index]
}

// FindPatternIndex finds the index of a pattern that matches the given pattern
func (idx *Index) FindPatternIndex(pattern *model.Pattern) int {
	if len(idx.index[0]) == 0 {
		return -1
	}
	
	firstValue := pattern.Positions[0]
	candidates := idx.index[0][firstValue]
	
	for _, patternIdx := range candidates {
		if idx.patterns[patternIdx].Equals(pattern) {
			return patternIdx
		}
	}
	
	return -1
}

// UpdatePatternFrequency updates the frequency of a pattern at the given index
func (idx *Index) UpdatePatternFrequency(patternIndex int, frequency uint64) {
	if patternIndex >= 0 && patternIndex < len(idx.patterns) {
		idx.patterns[patternIndex].Frequency = frequency
	}
}

// PatternCount returns the total number of patterns in the index
func (idx *Index) PatternCount() int {
	return len(idx.patterns)
}
