package model

import (
	"fmt"
)

// GenerateAllPatterns generates all 27,720 valid patterns
// Valid pattern: 5 Diamond Rings, 4 Cash Stacks, 3 Silver Coins
func GenerateAllPatterns() ([]Pattern, error) {
	patterns := make([]Pattern, 0, 27720)
	positions := make([]PositionValue, 12)
	generatePatternsRecursive(positions, 0, 5, 4, 3, &patterns)
	
	if len(patterns) != 27720 {
		return nil, fmt.Errorf("expected 27,720 patterns, got %d", len(patterns))
	}
	
	return patterns, nil
}

// generatePatternsRecursive generates all patterns with given counts
func generatePatternsRecursive(
	positions []PositionValue,
	index int,
	diamondCount, cashCount, silverCount int,
	result *[]Pattern,
) {
	if index == 12 {
		var p Pattern
		copy(p.Positions[:], positions)
		p.Frequency = 1
		*result = append(*result, p)
		return
	}
	
	remaining := 12 - index
	
	if diamondCount > 0 && diamondCount <= remaining {
		positions[index] = DiamondRing
		generatePatternsRecursive(positions, index+1, diamondCount-1, cashCount, silverCount, result)
	}
	
	if cashCount > 0 && cashCount <= remaining {
		positions[index] = CashStack
		generatePatternsRecursive(positions, index+1, diamondCount, cashCount-1, silverCount, result)
	}
	
	if silverCount > 0 && silverCount <= remaining {
		positions[index] = SilverCoin
		generatePatternsRecursive(positions, index+1, diamondCount, cashCount, silverCount-1, result)
	}
}

// ValidatePattern checks if a pattern is valid
func ValidatePattern(p *Pattern) bool {
	diamondCount := 0
	cashCount := 0
	silverCount := 0
	
	for i := 0; i < 12; i++ {
		switch p.Positions[i] {
		case DiamondRing:
			diamondCount++
		case CashStack:
			cashCount++
		case SilverCoin:
			silverCount++
		default:
			return false
		}
	}
	
	return diamondCount == 5 && cashCount == 4 && silverCount == 3
}
