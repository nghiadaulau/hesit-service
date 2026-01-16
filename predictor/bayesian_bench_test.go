package predictor

import (
	"hesit-service/model"
	"testing"
)

func BenchmarkPredict_EmptyPartial(b *testing.B) {
	patterns, err := model.GenerateAllPatterns()
	if err != nil {
		b.Fatalf("failed to generate patterns: %v", err)
	}
	
	patternPtrs := make([]*model.Pattern, len(patterns))
	for i := range patterns {
		patternPtrs[i] = &patterns[i]
	}
	
	pred := NewPredictor(0.75)
	partial := model.PartialPattern{}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = pred.Predict(partial, patternPtrs)
	}
}

func BenchmarkPredict_SinglePosition(b *testing.B) {
	patterns, err := model.GenerateAllPatterns()
	if err != nil {
		b.Fatalf("failed to generate patterns: %v", err)
	}
	
	patternPtrs := make([]*model.Pattern, len(patterns))
	for i := range patterns {
		patternPtrs[i] = &patterns[i]
	}
	
	pred := NewPredictor(0.75)
	partial := model.PartialPattern{
		0: model.DiamondRing,
	}
	
	// Filter patterns first (simulating matcher)
	matched := make([]*model.Pattern, 0)
	for _, p := range patternPtrs {
		if p.Matches(partial) {
			matched = append(matched, p)
		}
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = pred.Predict(partial, matched)
	}
}

func BenchmarkPredict_MultiplePositions(b *testing.B) {
	patterns, err := model.GenerateAllPatterns()
	if err != nil {
		b.Fatalf("failed to generate patterns: %v", err)
	}
	
	patternPtrs := make([]*model.Pattern, len(patterns))
	for i := range patterns {
		patternPtrs[i] = &patterns[i]
	}
	
	pred := NewPredictor(0.75)
	partial := model.PartialPattern{
		0: model.DiamondRing,
		1: model.CashStack,
		2: model.SilverCoin,
		3: model.DiamondRing,
		4: model.CashStack,
	}
	
	// Filter patterns first
	matched := make([]*model.Pattern, 0)
	for _, p := range patternPtrs {
		if p.Matches(partial) {
			matched = append(matched, p)
		}
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = pred.Predict(partial, matched)
	}
}
