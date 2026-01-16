package model

import (
	"testing"
)

func TestPatternMatches(t *testing.T) {
	pattern := &Pattern{
		Positions: [12]PositionValue{1, 2, 3, 1, 2, 3, 1, 2, 3, 1, 2, 3},
	}
	
	tests := []struct {
		name     string
		partial  PartialPattern
		expected bool
	}{
		{
			name:     "empty partial matches",
			partial:  PartialPattern{},
			expected: true,
		},
		{
			name:     "matching single position",
			partial:  PartialPattern{0: DiamondRing},
			expected: true,
		},
		{
			name:     "matching multiple positions",
			partial:  PartialPattern{0: DiamondRing, 1: CashStack, 2: SilverCoin},
			expected: true,
		},
		{
			name:     "non-matching position",
			partial:  PartialPattern{0: CashStack},
			expected: false,
		},
		{
			name:     "out of range position",
			partial:  PartialPattern{12: DiamondRing},
			expected: false,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := pattern.Matches(tt.partial)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestPatternEquals(t *testing.T) {
	p1 := &Pattern{
		Positions: [12]PositionValue{1, 2, 3, 1, 2, 3, 1, 2, 3, 1, 2, 3},
	}
	p2 := &Pattern{
		Positions: [12]PositionValue{1, 2, 3, 1, 2, 3, 1, 2, 3, 1, 2, 3},
	}
	p3 := &Pattern{
		Positions: [12]PositionValue{1, 2, 3, 1, 2, 3, 1, 2, 3, 1, 2, 1},
	}
	
	if !p1.Equals(p2) {
		t.Error("p1 should equal p2")
	}
	if p1.Equals(p3) {
		t.Error("p1 should not equal p3")
	}
}

func TestPatternSerialization(t *testing.T) {
	original := &Pattern{
		Positions: [12]PositionValue{1, 2, 3, 1, 2, 3, 1, 2, 3, 1, 2, 3},
		Frequency: 42,
	}
	
	// Test position serialization
	bytes := original.ToBytes()
	if len(bytes) != 12 {
		t.Errorf("expected 12 bytes, got %d", len(bytes))
	}
	
	deserialized := &Pattern{}
	if err := deserialized.FromBytes(bytes); err != nil {
		t.Fatalf("failed to deserialize: %v", err)
	}
	
	if !original.Equals(deserialized) {
		t.Error("deserialized pattern does not match original")
	}
	
	// Test frequency serialization
	freqBytes := original.FrequencyBytes()
	if len(freqBytes) != 8 {
		t.Errorf("expected 8 bytes, got %d", len(freqBytes))
	}
	
	deserialized.SetFrequencyFromBytes(freqBytes)
	if deserialized.Frequency != original.Frequency {
		t.Errorf("expected frequency %d, got %d", original.Frequency, deserialized.Frequency)
	}
}
