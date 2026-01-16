package storage

import (
	"encoding/binary"
	"fmt"
	"hesit-service/model"
	"os"
	"path/filepath"
	"sync"
)

type FileStorage struct {
	patternsFile string
	frequenciesFile string
	mu           sync.RWMutex
}

func NewFileStorage(dataDir string) *FileStorage {
	if dataDir == "" {
		dataDir = "./data"
	}
	
	os.MkdirAll(dataDir, 0755)
	
	return &FileStorage{
		patternsFile:    filepath.Join(dataDir, "patterns.bin"),
		frequenciesFile: filepath.Join(dataDir, "frequencies.bin"),
	}
}

// SavePatterns saves all patterns to disk
// Format: Each pattern is 12 bytes (positions) + 8 bytes (frequency)
func (fs *FileStorage) SavePatterns(patterns []*model.Pattern) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	
	// Write patterns file (positions only)
	patternsFile, err := os.Create(fs.patternsFile)
	if err != nil {
		return fmt.Errorf("failed to create patterns file: %w", err)
	}
	defer patternsFile.Close()
	
	// Write frequencies file
	frequenciesFile, err := os.Create(fs.frequenciesFile)
	if err != nil {
		return fmt.Errorf("failed to create frequencies file: %w", err)
	}
	defer frequenciesFile.Close()
	
	// Write pattern count
	countBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(countBuf, uint32(len(patterns)))
	if _, err := patternsFile.Write(countBuf); err != nil {
		return fmt.Errorf("failed to write pattern count: %w", err)
	}
	
	// Write each pattern
	for _, pattern := range patterns {
		// Write positions (12 bytes)
		posBytes := pattern.ToBytes()
		if _, err := patternsFile.Write(posBytes); err != nil {
			return fmt.Errorf("failed to write pattern positions: %w", err)
		}
		
		// Write frequency (8 bytes)
		freqBytes := pattern.FrequencyBytes()
		if _, err := frequenciesFile.Write(freqBytes); err != nil {
			return fmt.Errorf("failed to write pattern frequency: %w", err)
		}
	}
	
	return nil
}

func (fs *FileStorage) LoadPatterns() ([]*model.Pattern, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	
	if _, err := os.Stat(fs.patternsFile); os.IsNotExist(err) {
		return nil, nil
	}
	
	patternsFile, err := os.Open(fs.patternsFile)
	if err != nil {
		return nil, fmt.Errorf("failed to open patterns file: %w", err)
	}
	defer patternsFile.Close()
	
	frequenciesFile, err := os.Open(fs.frequenciesFile)
	if err != nil {
		return nil, fmt.Errorf("failed to open frequencies file: %w", err)
	}
	defer frequenciesFile.Close()
	
	countBuf := make([]byte, 4)
	if _, err := patternsFile.Read(countBuf); err != nil {
		return nil, fmt.Errorf("failed to read pattern count: %w", err)
	}
	count := binary.BigEndian.Uint32(countBuf)
	
	patterns := make([]*model.Pattern, 0, count)
	
	for i := uint32(0); i < count; i++ {
		pattern := &model.Pattern{}
		
		posBytes := make([]byte, 12)
		if _, err := patternsFile.Read(posBytes); err != nil {
			return nil, fmt.Errorf("failed to read pattern positions: %w", err)
		}
		if err := pattern.FromBytes(posBytes); err != nil {
			return nil, fmt.Errorf("failed to parse pattern positions: %w", err)
		}
		
		freqBytes := make([]byte, 8)
		if _, err := frequenciesFile.Read(freqBytes); err != nil {
			return nil, fmt.Errorf("failed to read pattern frequency: %w", err)
		}
		if err := pattern.SetFrequencyFromBytes(freqBytes); err != nil {
			return nil, fmt.Errorf("failed to parse pattern frequency: %w", err)
		}
		
		patterns = append(patterns, pattern)
	}
	
	return patterns, nil
}

func (fs *FileStorage) UpdatePatternFrequency(patternIndex int, frequency uint64) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	
	patterns, err := fs.LoadPatterns()
	if err != nil {
		return err
	}
	
	if patternIndex < 0 || patternIndex >= len(patterns) {
		return fmt.Errorf("invalid pattern index: %d", patternIndex)
	}
	
	patterns[patternIndex].Frequency = frequency
	return fs.SavePatterns(patterns)
}

func (fs *FileStorage) IncrementPatternFrequency(patternIndex int) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	
	frequenciesFile, err := os.OpenFile(fs.frequenciesFile, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("failed to open frequencies file: %w", err)
	}
	defer frequenciesFile.Close()
	
	offset := int64(4 + patternIndex*8)
	if _, err := frequenciesFile.Seek(offset, 0); err != nil {
		return fmt.Errorf("failed to seek to pattern frequency: %w", err)
	}
	
	freqBytes := make([]byte, 8)
	if _, err := frequenciesFile.Read(freqBytes); err != nil {
		return fmt.Errorf("failed to read current frequency: %w", err)
	}
	
	currentFreq := binary.BigEndian.Uint64(freqBytes)
	currentFreq++
	
	binary.BigEndian.PutUint64(freqBytes, currentFreq)
	if _, err := frequenciesFile.Seek(offset, 0); err != nil {
		return fmt.Errorf("failed to seek back: %w", err)
	}
	if _, err := frequenciesFile.Write(freqBytes); err != nil {
		return fmt.Errorf("failed to write updated frequency: %w", err)
	}
	
	return nil
}
