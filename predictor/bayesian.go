package predictor

import (
	"hesit-service/model"
	"math"
	"sort"
)

type Predictor struct {
	alpha float64
}

func NewPredictor(alpha float64) *Predictor {
	if alpha < 0.5 || alpha > 1.0 {
		alpha = 0.75
	}
	return &Predictor{alpha: alpha}
}

func (p *Predictor) Predict(
	partial model.PartialPattern,
	matchedPatterns []*model.Pattern,
) *model.RecommendationResponse {
	if len(matchedPatterns) == 0 {
		return &model.RecommendationResponse{
			Recommendations: []model.PredictionResult{},
			MatchedPatterns: 0,
			TotalFrequency:  0,
		}
	}
	
	var totalFreq uint64
	for _, pattern := range matchedPatterns {
		totalFreq += pattern.Frequency
	}
	
	unrevealedPositions := make([]int, 0, 12)
	for pos := 0; pos < 12; pos++ {
		if _, revealed := partial[pos]; !revealed {
			unrevealedPositions = append(unrevealedPositions, pos)
		}
	}
	
	predictions := make([]model.PredictionResult, 0, len(unrevealedPositions))
	for _, pos := range unrevealedPositions {
		pred := p.computePositionProbabilities(pos, matchedPatterns, totalFreq)
		predictions = append(predictions, pred)
	}
	
	sort.Slice(predictions, func(i, j int) bool {
		return predictions[i].Score > predictions[j].Score
	})
	
	return &model.RecommendationResponse{
		Recommendations: predictions,
		MatchedPatterns: len(matchedPatterns),
		TotalFrequency:  totalFreq,
	}
}

func (p *Predictor) computePositionProbabilities(
	position int,
	matchedPatterns []*model.Pattern,
	totalFreq uint64,
) model.PredictionResult {
	var diamondFreq, cashFreq, silverFreq uint64
	
	for _, pattern := range matchedPatterns {
		freq := pattern.Frequency
		value := pattern.Positions[position]
		
		switch value {
		case model.DiamondRing:
			diamondFreq += freq
		case model.CashStack:
			cashFreq += freq
		case model.SilverCoin:
			silverFreq += freq
		}
	}
	
	probDiamond := float64(diamondFreq) / float64(totalFreq)
	probCash := float64(cashFreq) / float64(totalFreq)
	probSilver := float64(silverFreq) / float64(totalFreq)
	
	if totalFreq == 0 {
		probDiamond = 1.0 / 3.0
		probCash = 1.0 / 3.0
		probSilver = 1.0 / 3.0
	}
	
	score := probDiamond - p.alpha*probSilver
	
	probDiamond = roundToDecimal(probDiamond, 6)
	probCash = roundToDecimal(probCash, 6)
	probSilver = roundToDecimal(probSilver, 6)
	score = roundToDecimal(score, 6)
	
	return model.PredictionResult{
		Position:    position,
		ProbDiamond: probDiamond,
		ProbCash:    probCash,
		ProbSilver:  probSilver,
		Score:       score,
	}
}

func roundToDecimal(val float64, decimals int) float64 {
	multiplier := math.Pow(10, float64(decimals))
	return math.Round(val*multiplier) / multiplier
}

func (p *Predictor) SetAlpha(alpha float64) {
	if alpha >= 0.5 && alpha <= 1.0 {
		p.alpha = alpha
	}
}
