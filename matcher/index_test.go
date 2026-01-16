package matcher

import (
	"hesit-service/model"
	"testing"
)

func TestIndexCreation(t *testing.T) {
	patterns := []*model.Pattern{
		{Positions: [12]model.PositionValue{1, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3}},
		{Positions: [12]model.PositionValue{1, 1, 1, 1, 2, 2, 2, 2, 2, 3, 3, 3}},
		{Positions: [12]model.PositionValue{1, 1, 1, 2, 2, 2, 2, 2, 3, 3, 3, 3}},
	}
	
	idx := NewIndex(patterns)
	if idx.PatternCount() != 3 {
		t.Errorf("expected 3 patterns, got %d", idx.PatternCount())
	}
}

func TestIndexFindMatchingPatterns(t *testing.T) {
	patterns := []*model.Pattern{
		{Positions: [12]model.PositionValue{1, 2, 3, 1, 2, 3, 1, 2, 3, 1, 2, 3}},
		{Positions: [12]model.PositionValue{1, 2, 3, 1, 2, 3, 1, 2, 3, 1, 2, 1}},
		{Positions: [12]model.PositionValue{2, 2, 3, 1, 2, 3, 1, 2, 3, 1, 2, 3}},
	}
	
	idx := NewIndex(patterns)
	
	tests := []struct {
		name           string
		partial        model.PartialPattern
		expectedCount  int
	}{
		{
			name:          "empty partial returns all",
			partial:       model.PartialPattern{},
			expectedCount: 3,
		},
		{
			name:          "match first position",
			partial:       model.PartialPattern{0: model.DiamondRing},
			expectedCount: 2, // First two patterns have DiamondRing at position 0
		},
		{
			name:          "match multiple positions",
			partial:       model.PartialPattern{0: model.DiamondRing, 1: model.CashStack},
			expectedCount: 2,
		},
		{
			name:          "match CashStack at position 0",
			partial:       model.PartialPattern{0: model.CashStack},
			expectedCount: 1, // Only third pattern has CashStack at position 0
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matched := idx.FindMatchingPatterns(tt.partial)
			if len(matched) != tt.expectedCount {
				t.Errorf("expected %d matches, got %d", tt.expectedCount, len(matched))
			}
			
			// Verify all matches are correct
			for _, pattern := range matched {
				if !pattern.Matches(tt.partial) {
					t.Errorf("pattern does not match partial: %v", pattern.Positions)
				}
			}
		})
	}
}

func TestIndexFindPatternIndex(t *testing.T) {
	patterns := []*model.Pattern{
		{Positions: [12]model.PositionValue{1, 2, 3, 1, 2, 3, 1, 2, 3, 1, 2, 3}},
		{Positions: [12]model.PositionValue{1, 2, 3, 1, 2, 3, 1, 2, 3, 1, 2, 1}},
		{Positions: [12]model.PositionValue{2, 2, 3, 1, 2, 3, 1, 2, 3, 1, 2, 3}},
	}
	
	idx := NewIndex(patterns)
	
	for i, pattern := range patterns {
		foundIdx := idx.FindPatternIndex(pattern)
		if foundIdx != i {
			t.Errorf("expected pattern %d at index %d, found at %d", i, i, foundIdx)
		}
	}
	
	// Test non-existent pattern
	nonExistent := &model.Pattern{
		Positions: [12]model.PositionValue{3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3},
	}
	if idx.FindPatternIndex(nonExistent) != -1 {
		t.Error("expected -1 for non-existent pattern")
	}
}

func TestIndexUpdateFrequency(t *testing.T) {
	patterns := []*model.Pattern{
		{Positions: [12]model.PositionValue{1, 2, 3, 1, 2, 3, 1, 2, 3, 1, 2, 3}, Frequency: 10},
	}
	
	idx := NewIndex(patterns)
	idx.UpdatePatternFrequency(0, 20)
	
	updated := idx.GetPattern(0)
	if updated.Frequency != 20 {
		t.Errorf("expected frequency 20, got %d", updated.Frequency)
	}
}
