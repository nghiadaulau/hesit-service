package service

import (
	"fmt"
	"hesit-service/matcher"
	"hesit-service/model"
	"hesit-service/predictor"
	"hesit-service/storage"
	"sync"
)

type Service struct {
	index     *matcher.Index
	predictor *predictor.Predictor
	storage   *storage.FileStorage
	mu        sync.RWMutex
}

func NewService(dataDir string) (*Service, error) {
	store := storage.NewFileStorage(dataDir)
	
	patterns, err := store.LoadPatterns()
	if err != nil {
		return nil, fmt.Errorf("failed to load patterns: %w", err)
	}
	
	if len(patterns) == 0 {
		patternSlice, err := model.GenerateAllPatterns()
		if err != nil {
			return nil, fmt.Errorf("failed to generate patterns: %w", err)
		}
		
		patterns = make([]*model.Pattern, len(patternSlice))
		for i := range patternSlice {
			patterns[i] = &patternSlice[i]
		}
		
		if err := store.SavePatterns(patterns); err != nil {
			return nil, fmt.Errorf("failed to save patterns: %w", err)
		}
	}
	
	idx := matcher.NewIndex(patterns)
	pred := predictor.NewPredictor(0.75)
	
	return &Service{
		index:     idx,
		predictor: pred,
		storage:   store,
	}, nil
}

func (s *Service) Predict(req *model.PredictRequest) (*model.RecommendationResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	partial := make(model.PartialPattern)
	for pos, val := range req.Revealed {
		if pos < 0 || pos >= 12 {
			return nil, fmt.Errorf("invalid position: %d (must be 0-11)", pos)
		}
		if val < 1 || val > 3 {
			return nil, fmt.Errorf("invalid value: %d (must be 1-3)", val)
		}
		partial[pos] = model.PositionValue(val)
	}
	
	if req.Alpha > 0 {
		s.predictor.SetAlpha(req.Alpha)
	}
	
	matchedPatterns := s.index.FindMatchingPatterns(partial)
	result := s.predictor.Predict(partial, matchedPatterns)
	
	return result, nil
}

func (s *Service) Update(req *model.UpdateRequest) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	pattern := &model.Pattern{
		Positions: req.Pattern,
	}
	
	patternIndex := s.index.FindPatternIndex(pattern)
	if patternIndex < 0 {
		return fmt.Errorf("pattern not found")
	}
	
	currentPattern := s.index.GetPattern(patternIndex)
	currentPattern.Frequency++
	
	if err := s.storage.IncrementPatternFrequency(patternIndex); err != nil {
		patterns := make([]*model.Pattern, s.index.PatternCount())
		for i := 0; i < s.index.PatternCount(); i++ {
			patterns[i] = s.index.GetPattern(i)
		}
		if err := s.storage.SavePatterns(patterns); err != nil {
			return fmt.Errorf("failed to save pattern update: %w", err)
		}
	}
	
	return nil
}

func (s *Service) GetStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	totalFreq := uint64(0)
	for i := 0; i < s.index.PatternCount(); i++ {
		totalFreq += s.index.GetPattern(i).Frequency
	}
	
	return map[string]interface{}{
		"total_patterns": s.index.PatternCount(),
		"total_frequency": totalFreq,
	}
}
