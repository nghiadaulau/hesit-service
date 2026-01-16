package matcher

import (
	"hesit-service/model"
	"testing"
)

func BenchmarkIndexCreation(b *testing.B) {
	// Generate all patterns for realistic benchmark
	patterns, err := model.GenerateAllPatterns()
	if err != nil {
		b.Fatalf("failed to generate patterns: %v", err)
	}
	
	patternPtrs := make([]*model.Pattern, len(patterns))
	for i := range patterns {
		patternPtrs[i] = &patterns[i]
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = NewIndex(patternPtrs)
	}
}

func BenchmarkFindMatchingPatterns_Empty(b *testing.B) {
	patterns, err := model.GenerateAllPatterns()
	if err != nil {
		b.Fatalf("failed to generate patterns: %v", err)
	}
	
	patternPtrs := make([]*model.Pattern, len(patterns))
	for i := range patterns {
		patternPtrs[i] = &patterns[i]
	}
	
	idx := NewIndex(patternPtrs)
	partial := model.PartialPattern{}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = idx.FindMatchingPatterns(partial)
	}
}

func BenchmarkFindMatchingPatterns_SinglePosition(b *testing.B) {
	patterns, err := model.GenerateAllPatterns()
	if err != nil {
		b.Fatalf("failed to generate patterns: %v", err)
	}
	
	patternPtrs := make([]*model.Pattern, len(patterns))
	for i := range patterns {
		patternPtrs[i] = &patterns[i]
	}
	
	idx := NewIndex(patternPtrs)
	partial := model.PartialPattern{
		0: model.DiamondRing,
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = idx.FindMatchingPatterns(partial)
	}
}

func BenchmarkFindMatchingPatterns_MultiplePositions(b *testing.B) {
	patterns, err := model.GenerateAllPatterns()
	if err != nil {
		b.Fatalf("failed to generate patterns: %v", err)
	}
	
	patternPtrs := make([]*model.Pattern, len(patterns))
	for i := range patterns {
		patternPtrs[i] = &patterns[i]
	}
	
	idx := NewIndex(patternPtrs)
	partial := model.PartialPattern{
		0: model.DiamondRing,
		1: model.CashStack,
		2: model.SilverCoin,
		3: model.DiamondRing,
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = idx.FindMatchingPatterns(partial)
	}
}

func BenchmarkFindPatternIndex(b *testing.B) {
	patterns, err := model.GenerateAllPatterns()
	if err != nil {
		b.Fatalf("failed to generate patterns: %v", err)
	}
	
	patternPtrs := make([]*model.Pattern, len(patterns))
	for i := range patterns {
		patternPtrs[i] = &patterns[i]
	}
	
	idx := NewIndex(patternPtrs)
	targetPattern := patternPtrs[1000] // Use a pattern from the middle
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = idx.FindPatternIndex(targetPattern)
	}
}
