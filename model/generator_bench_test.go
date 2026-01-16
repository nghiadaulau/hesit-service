package model

import (
	"testing"
)

func BenchmarkGenerateAllPatterns(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, err := GenerateAllPatterns()
		if err != nil {
			b.Fatalf("failed to generate patterns: %v", err)
		}
	}
}

func BenchmarkPatternHash(b *testing.B) {
	patterns, err := GenerateAllPatterns()
	if err != nil {
		b.Fatalf("failed to generate patterns: %v", err)
	}
	
	pattern := &patterns[0]
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = pattern.Hash()
	}
}

func BenchmarkPatternMatches(b *testing.B) {
	patterns, err := GenerateAllPatterns()
	if err != nil {
		b.Fatalf("failed to generate patterns: %v", err)
	}
	
	pattern := &patterns[0]
	partial := PartialPattern{
		0: DiamondRing,
		1: CashStack,
		2: SilverCoin,
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = pattern.Matches(partial)
	}
}
