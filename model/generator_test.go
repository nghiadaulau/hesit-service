package model

import (
	"testing"
)

func TestGenerateAllPatterns(t *testing.T) {
	patterns, err := GenerateAllPatterns()
	if err != nil {
		t.Fatalf("failed to generate patterns: %v", err)
	}
	
	expectedCount := 27720
	if len(patterns) != expectedCount {
		t.Errorf("expected %d patterns, got %d", expectedCount, len(patterns))
	}
}

func TestPatternUniqueness(t *testing.T) {
	patterns, err := GenerateAllPatterns()
	if err != nil {
		t.Fatalf("failed to generate patterns: %v", err)
	}
	
	// Check uniqueness using a map
	seen := make(map[uint64]bool)
	for i, pattern := range patterns {
		hash := pattern.Hash()
		if seen[hash] {
			t.Errorf("duplicate pattern found at index %d", i)
		}
		seen[hash] = true
	}
	
	if len(seen) != len(patterns) {
		t.Errorf("expected %d unique patterns, found %d", len(patterns), len(seen))
	}
}

func TestPatternValidation(t *testing.T) {
	patterns, err := GenerateAllPatterns()
	if err != nil {
		t.Fatalf("failed to generate patterns: %v", err)
	}
	
	// Validate all patterns
	for i, pattern := range patterns {
		if !ValidatePattern(&pattern) {
			t.Errorf("pattern at index %d is invalid", i)
		}
	}
}

func TestPatternDistribution(t *testing.T) {
	patterns, err := GenerateAllPatterns()
	if err != nil {
		t.Fatalf("failed to generate patterns: %v", err)
	}
	
	// Sample a few patterns and verify distribution
	for i := 0; i < 10 && i < len(patterns); i++ {
		pattern := &patterns[i]
		diamondCount := 0
		cashCount := 0
		silverCount := 0
		
		for _, val := range pattern.Positions {
			switch val {
			case DiamondRing:
				diamondCount++
			case CashStack:
				cashCount++
			case SilverCoin:
				silverCount++
			}
		}
		
		if diamondCount != 5 || cashCount != 4 || silverCount != 3 {
			t.Errorf("pattern %d: expected 5 diamonds, 4 cash, 3 silver; got %d, %d, %d",
				i, diamondCount, cashCount, silverCount)
		}
	}
}
