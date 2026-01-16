package service

import (
	"hesit-service/model"
	"os"
	"testing"
)

func TestServicePredict(t *testing.T) {
	// Use temporary directory for testing
	dataDir := t.TempDir()
	
	svc, err := NewService(dataDir)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}
	
	req := &model.PredictRequest{
		Revealed: map[int]uint8{
			0: 1, // DiamondRing at position 0
			1: 2, // CashStack at position 1
		},
		Alpha: 0.75,
	}
	
	result, err := svc.Predict(req)
	if err != nil {
		t.Fatalf("prediction failed: %v", err)
	}
	
	if result.MatchedPatterns == 0 {
		t.Error("expected matched patterns, got 0")
	}
	
	if len(result.Recommendations) == 0 {
		t.Error("expected recommendations, got none")
	}
	
	// Verify all recommendations are for unrevealed positions
	revealed := map[int]bool{0: true, 1: true}
	for _, rec := range result.Recommendations {
		if revealed[rec.Position] {
			t.Errorf("recommendation for revealed position %d", rec.Position)
		}
	}
}

func TestServiceUpdate(t *testing.T) {
	dataDir := t.TempDir()
	
	svc, err := NewService(dataDir)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}
	
	// Get initial stats
	initialStats := svc.GetStats()
	initialFreq := initialStats["total_frequency"].(uint64)
	
	// Create a valid pattern (5 diamonds, 4 cash, 3 silver)
	pattern := [12]model.PositionValue{1, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3}
	
	req := &model.UpdateRequest{
		Pattern: pattern,
	}
	
	err = svc.Update(req)
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	
	// Verify frequency increased
	stats := svc.GetStats()
	newFreq := stats["total_frequency"].(uint64)
	
	if newFreq != initialFreq+1 {
		t.Errorf("expected frequency %d, got %d", initialFreq+1, newFreq)
	}
}

func TestServiceInvalidPattern(t *testing.T) {
	dataDir := t.TempDir()
	
	svc, err := NewService(dataDir)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}
	
	req := &model.PredictRequest{
		Revealed: map[int]uint8{
			0: 1,
			15: 2, // Invalid position
		},
	}
	
	_, err = svc.Predict(req)
	if err == nil {
		t.Error("expected error for invalid position")
	}
}

func TestServiceInvalidValue(t *testing.T) {
	dataDir := t.TempDir()
	
	svc, err := NewService(dataDir)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}
	
	req := &model.PredictRequest{
		Revealed: map[int]uint8{
			0: 4, // Invalid value (must be 1-3)
		},
	}
	
	_, err = svc.Predict(req)
	if err == nil {
		t.Error("expected error for invalid value")
	}
}

func TestServiceStats(t *testing.T) {
	dataDir := t.TempDir()
	
	svc, err := NewService(dataDir)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}
	
	stats := svc.GetStats()
	
	if stats["total_patterns"] != 27720 {
		t.Errorf("expected 27720 patterns, got %d", stats["total_patterns"])
	}
	
	if stats["total_frequency"] == nil {
		t.Error("expected total_frequency in stats")
	}
}

// Cleanup function for tests
func cleanupTestData(dataDir string) {
	os.RemoveAll(dataDir)
}
