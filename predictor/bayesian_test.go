package predictor

import (
	"hesit-service/model"
	"testing"
)

func TestPredictorBasic(t *testing.T) {
	pred := NewPredictor(0.75)
	
	patterns := []*model.Pattern{
		{Positions: [12]model.PositionValue{1, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3}, Frequency: 10},
		{Positions: [12]model.PositionValue{1, 1, 1, 1, 2, 2, 2, 2, 2, 3, 3, 3}, Frequency: 20},
		{Positions: [12]model.PositionValue{1, 1, 1, 2, 2, 2, 2, 2, 3, 3, 3, 3}, Frequency: 10},
	}
	
	partial := model.PartialPattern{
		0: model.DiamondRing,
		1: model.DiamondRing,
	}
	
	result := pred.Predict(partial, patterns)
	
	if result.MatchedPatterns != 3 {
		t.Errorf("expected 3 matched patterns, got %d", result.MatchedPatterns)
	}
	
	if result.TotalFrequency != 40 {
		t.Errorf("expected total frequency 40, got %d", result.TotalFrequency)
	}
	
	if len(result.Recommendations) == 0 {
		t.Error("expected recommendations, got none")
	}
}

func TestBayesianProbabilityCorrectness(t *testing.T) {
	pred := NewPredictor(0.75)
	
	// Create patterns where position 2 is always DiamondRing
	patterns := []*model.Pattern{
		{Positions: [12]model.PositionValue{1, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3}, Frequency: 10},
		{Positions: [12]model.PositionValue{1, 1, 1, 1, 2, 2, 2, 2, 2, 3, 3, 3}, Frequency: 10},
	}
	
	partial := model.PartialPattern{
		0: model.DiamondRing,
	}
	
	result := pred.Predict(partial, patterns)
	
	// Find prediction for position 2
	var pos2Pred *model.PredictionResult
	for i := range result.Recommendations {
		if result.Recommendations[i].Position == 2 {
			pos2Pred = &result.Recommendations[i]
			break
		}
	}
	
	if pos2Pred == nil {
		t.Fatal("no prediction found for position 2")
	}
	
	// Position 2 should have probability 1.0 for DiamondRing
	if pos2Pred.ProbDiamond != 1.0 {
		t.Errorf("expected ProbDiamond=1.0, got %f", pos2Pred.ProbDiamond)
	}
	
	if pos2Pred.ProbCash != 0.0 {
		t.Errorf("expected ProbCash=0.0, got %f", pos2Pred.ProbCash)
	}
	
	if pos2Pred.ProbSilver != 0.0 {
		t.Errorf("expected ProbSilver=0.0, got %f", pos2Pred.ProbSilver)
	}
}

func TestRecommendationRanking(t *testing.T) {
	pred := NewPredictor(0.75)
	
	// Create patterns with different distributions at position 5
	patterns := []*model.Pattern{
		// Position 5 = DiamondRing (frequency 30)
		{Positions: [12]model.PositionValue{1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3}, Frequency: 30},
		// Position 5 = CashStack (frequency 10)
		{Positions: [12]model.PositionValue{1, 1, 1, 1, 1, 2, 2, 2, 2, 2, 3, 3}, Frequency: 10},
		// Position 5 = SilverCoin (frequency 10)
		{Positions: [12]model.PositionValue{1, 1, 1, 1, 1, 3, 2, 2, 2, 2, 3, 3}, Frequency: 10},
	}
	
	partial := model.PartialPattern{
		0: model.DiamondRing,
	}
	
	result := pred.Predict(partial, patterns)
	
	// Find prediction for position 5
	var pos5Pred *model.PredictionResult
	for i := range result.Recommendations {
		if result.Recommendations[i].Position == 5 {
			pos5Pred = &result.Recommendations[i]
			break
		}
	}
	
	if pos5Pred == nil {
		t.Fatal("no prediction found for position 5")
	}
	
	// Position 5 should have highest probability for DiamondRing
	if pos5Pred.ProbDiamond <= pos5Pred.ProbCash || pos5Pred.ProbDiamond <= pos5Pred.ProbSilver {
		t.Errorf("DiamondRing should have highest probability, got: D=%f, C=%f, S=%f",
			pos5Pred.ProbDiamond, pos5Pred.ProbCash, pos5Pred.ProbSilver)
	}
	
	// Score should be positive (DiamondRing - alpha*SilverCoin)
	expectedScore := pos5Pred.ProbDiamond - 0.75*pos5Pred.ProbSilver
	// Use tolerance for floating point comparison
	tolerance := 0.000001
	diff := pos5Pred.Score - expectedScore
	if diff < 0 {
		diff = -diff
	}
	if diff > tolerance {
		t.Errorf("expected score %f, got %f (diff: %f)", expectedScore, pos5Pred.Score, diff)
	}
}

func TestRecommendationSorting(t *testing.T) {
	pred := NewPredictor(0.75)
	
	patterns := []*model.Pattern{
		{Positions: [12]model.PositionValue{1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3}, Frequency: 10},
		{Positions: [12]model.PositionValue{1, 1, 1, 1, 1, 2, 2, 2, 2, 2, 3, 3}, Frequency: 10},
		{Positions: [12]model.PositionValue{1, 1, 1, 1, 1, 3, 2, 2, 2, 2, 3, 3}, Frequency: 10},
	}
	
	partial := model.PartialPattern{
		0: model.DiamondRing,
	}
	
	result := pred.Predict(partial, patterns)
	
	// Verify recommendations are sorted by score descending
	for i := 1; i < len(result.Recommendations); i++ {
		if result.Recommendations[i].Score > result.Recommendations[i-1].Score {
			t.Errorf("recommendations not sorted: score at %d (%f) > score at %d (%f)",
				i, result.Recommendations[i].Score, i-1, result.Recommendations[i-1].Score)
		}
	}
}

func TestEmptyPatterns(t *testing.T) {
	pred := NewPredictor(0.75)
	
	result := pred.Predict(model.PartialPattern{}, []*model.Pattern{})
	
	if result.MatchedPatterns != 0 {
		t.Errorf("expected 0 matched patterns, got %d", result.MatchedPatterns)
	}
	
	if len(result.Recommendations) != 0 {
		t.Errorf("expected 0 recommendations, got %d", len(result.Recommendations))
	}
}

func TestAlphaParameter(t *testing.T) {
	pred1 := NewPredictor(0.5)
	pred2 := NewPredictor(1.0)
	
	patterns := []*model.Pattern{
		{Positions: [12]model.PositionValue{1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3}, Frequency: 10},
		{Positions: [12]model.PositionValue{1, 1, 1, 1, 1, 3, 2, 2, 2, 2, 3, 3}, Frequency: 10},
	}
	
	partial := model.PartialPattern{0: model.DiamondRing}
	
	result1 := pred1.Predict(partial, patterns)
	result2 := pred2.Predict(partial, patterns)
	
	// Find position 5 predictions
	var pos5Pred1, pos5Pred2 *model.PredictionResult
	for i := range result1.Recommendations {
		if result1.Recommendations[i].Position == 5 {
			pos5Pred1 = &result1.Recommendations[i]
			break
		}
	}
	for i := range result2.Recommendations {
		if result2.Recommendations[i].Position == 5 {
			pos5Pred2 = &result2.Recommendations[i]
			break
		}
	}
	
	if pos5Pred1 == nil || pos5Pred2 == nil {
		t.Fatal("missing predictions")
	}
	
	// Higher alpha should give lower score (more penalty for SilverCoin)
	if pos5Pred1.Score <= pos5Pred2.Score {
		t.Errorf("alpha=0.5 should give higher score than alpha=1.0, got %f vs %f",
			pos5Pred1.Score, pos5Pred2.Score)
	}
}
