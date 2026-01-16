package model

import (
	"encoding/binary"
	"fmt"
)

// PositionValue represents the value at a vault position
type PositionValue uint8

const (
	DiamondRing PositionValue = 1
	CashStack   PositionValue = 2
	SilverCoin  PositionValue = 3
)

// Pattern represents a complete 12-position vault pattern
type Pattern struct {
	Positions [12]PositionValue
	Frequency uint64
}

// PatternID is a unique identifier for a pattern (used for indexing)
type PatternID uint32

// PartialPattern represents revealed positions in a vault
type PartialPattern map[int]PositionValue

// PredictionResult contains the prediction for a single position
type PredictionResult struct {
	Position    int     `json:"position"`
	ProbDiamond float64 `json:"prob_diamond"`
	ProbCash    float64 `json:"prob_cash"`
	ProbSilver  float64 `json:"prob_silver"`
	Score       float64 `json:"score"`
}

// RecommendationResponse contains ranked predictions for all unrevealed positions
type RecommendationResponse struct {
	Recommendations []PredictionResult `json:"recommendations"`
	MatchedPatterns int                `json:"matched_patterns"`
	TotalFrequency  uint64             `json:"total_frequency"`
}

// UpdateRequest contains a complete pattern result after a game
type UpdateRequest struct {
	Pattern [12]PositionValue `json:"pattern"`
}

// PredictRequest contains partial revealed positions
type PredictRequest struct {
	Revealed map[int]uint8 `json:"revealed"`
	Alpha    float64       `json:"alpha,omitempty"`
}

// ToPattern converts a [12]uint8 to Pattern
func ToPattern(positions [12]uint8) Pattern {
	var p Pattern
	for i := 0; i < 12; i++ {
		p.Positions[i] = PositionValue(positions[i])
	}
	return p
}

// Matches checks if this pattern matches the given partial pattern
func (p *Pattern) Matches(partial PartialPattern) bool {
	for pos, val := range partial {
		if pos < 0 || pos >= 12 {
			return false
		}
		if p.Positions[pos] != val {
			return false
		}
	}
	return true
}

// Equals checks if two patterns have the same positions
func (p *Pattern) Equals(other *Pattern) bool {
	for i := 0; i < 12; i++ {
		if p.Positions[i] != other.Positions[i] {
			return false
		}
	}
	return true
}

func (p *Pattern) Hash() uint64 {
	var hash uint64
	for i := 0; i < 12; i++ {
		hash = hash*31 + uint64(p.Positions[i])
	}
	return hash
}

// ToBytes serializes pattern positions to bytes
func (p *Pattern) ToBytes() []byte {
	buf := make([]byte, 12)
	for i := 0; i < 12; i++ {
		buf[i] = byte(p.Positions[i])
	}
	return buf
}

// FromBytes deserializes pattern positions from bytes
func (p *Pattern) FromBytes(data []byte) error {
	if len(data) < 12 {
		return fmt.Errorf("insufficient data: need 12 bytes, got %d", len(data))
	}
	for i := 0; i < 12; i++ {
		p.Positions[i] = PositionValue(data[i])
	}
	return nil
}

// FrequencyBytes serializes frequency to bytes
func (p *Pattern) FrequencyBytes() []byte {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, p.Frequency)
	return buf
}

// SetFrequencyFromBytes deserializes frequency from bytes
func (p *Pattern) SetFrequencyFromBytes(data []byte) error {
	if len(data) < 8 {
		return fmt.Errorf("insufficient data: need 8 bytes, got %d", len(data))
	}
	p.Frequency = binary.BigEndian.Uint64(data)
	return nil
}
