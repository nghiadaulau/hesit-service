# Monopoly Go – Bank Heist Pattern Recognition Service

A high-performance backend service in Golang that uses Bayesian pattern-based inference to predict vault positions in Monopoly Go's Bank Heist game.

## Overview

This service solves the pattern recognition problem for a 12-position vault where each position can contain:
- **1** = Diamond Ring (most valuable)
- **2** = Cash Stack (moderate value)
- **3** = Silver Coin (least valuable)

The system maintains 27,720 valid patterns (with distribution: 5 Diamond Rings, 4 Cash Stacks, 3 Silver Coins) and uses Bayesian inference to predict unrevealed positions based on partial information.

## Architecture

### Clean Architecture Separation

The codebase follows clean architecture principles with clear separation of concerns:

```
hesit-service/
├── model/          # Domain models and pattern generation
├── matcher/        # Pattern matching with indexing
├── predictor/      # Bayesian inference engine
├── storage/        # Pattern persistence layer
├── service/        # Business logic orchestration
├── api/            # HTTP API handlers
└── main.go         # Application entry point
```

### Component Responsibilities

#### 1. **Model Package** (`model/`)
- **Pattern**: Core data structure representing a 12-position vault pattern
- **Generator**: Generates all 27,720 valid patterns at startup
- **Validation**: Ensures pattern correctness (5 diamonds, 4 cash, 3 silver)

#### 2. **Matcher Package** (`matcher/`)
- **Index**: Fast pattern lookup structure
- **Indexing Strategy**: `index[position][value] -> []patternIndices`
- **Complexity**: O(k) where k is the number of revealed positions (vs O(n) brute force)

#### 3. **Predictor Package** (`predictor/`)
- **Bayesian Inference**: Computes posterior probabilities
- **Scoring**: `score = P(Diamond) - alpha * P(Silver)` where alpha ∈ [0.5, 1.0]
- **Ranking**: Sorts positions by recommendation score

#### 4. **Storage Package** (`storage/`)
- **FileStorage**: Lightweight file-based persistence
- **Format**: Binary files for patterns and frequencies
- **Incremental Updates**: Efficient frequency updates without full rewrite

#### 5. **Service Package** (`service/`)
- **Orchestration**: Coordinates all components
- **Thread Safety**: Mutex-protected concurrent access
- **Initialization**: Loads or generates patterns at startup

#### 6. **API Package** (`api/`)
- **REST Endpoints**: HTTP handlers for prediction and updates
- **JSON Serialization**: Request/response handling

## Algorithm: Bayesian Pattern-Based Inference

### Problem Formulation

Given:
- Partial revealed positions: `revealed = {pos: value, ...}`
- Set of patterns `P` with frequencies `f(p)` for each pattern `p`

Goal:
- Predict probabilities for unrevealed positions
- Rank positions by recommendation score

### Bayesian Interpretation

The algorithm treats pattern frequencies as **Bayesian priors**. When positions are revealed, we:

1. **Filter patterns** that match revealed positions: `P' = {p ∈ P | p matches revealed}`

2. **Compute posterior probabilities** for each unrevealed position `i`:
   ```
   P(Diamond|revealed) = Σ f(p) for p ∈ P' where p[i] = Diamond
                         ──────────────────────────────────────
                         Σ f(p) for p ∈ P'
   ```

3. **Calculate recommendation score**:
   ```
   score[i] = P(Diamond|revealed) - α * P(Silver|revealed)
   ```
   where `α ∈ [0.5, 1.0]` controls the penalty for Silver Coin.

4. **Rank positions** by score descending.

### Why This Works

- **Frequency as Prior**: Patterns that occurred more often are more likely
- **Conditional Probability**: Revealed positions constrain the solution space
- **Score Function**: Balances reward (Diamond) vs. penalty (Silver)

### Example

Suppose we have 3 patterns:
- Pattern A: `[1,1,1,1,1,2,2,2,2,3,3,3]` with frequency 10
- Pattern B: `[1,1,1,1,2,2,2,2,2,3,3,3]` with frequency 20
- Pattern C: `[1,1,1,2,2,2,2,2,3,3,3,3]` with frequency 10

Revealed: position 0 = DiamondRing (1)

All patterns match. For position 5:
- DiamondRing: frequency 10 (pattern A)
- CashStack: frequency 20 (pattern B)
- SilverCoin: frequency 10 (pattern C)
- Total frequency: 40

Probabilities:
- P(Diamond) = 10/40 = 0.25
- P(Cash) = 20/40 = 0.50
- P(Silver) = 10/40 = 0.25

Score (α=0.75): `0.25 - 0.75 * 0.25 = 0.0625`

## Performance Optimization

### Indexing Strategy

Instead of brute-force pattern matching (O(n) where n=27,720), we use an inverted index:

```
index[position][value] -> []patternIndices
```

**Complexity Analysis:**
- **Index Creation**: O(n * 12) = O(n) - one-time cost at startup
- **Pattern Matching**: O(k * m) where:
  - k = number of revealed positions
  - m = average patterns per position-value pair
- **Memory**: O(n * 12) ≈ 1.3MB for 27,720 patterns

**Trade-offs:**
- **Memory vs. Speed**: Index uses ~1.3MB RAM but enables O(k) matching vs O(n)
- **Index Maintenance**: Index is immutable; pattern frequencies updated in-place

### Benchmark Results

Run benchmarks with:
```bash
go test -bench=. -benchmem
```

Expected performance:
- **Index Creation**: ~50-100ms for 27,720 patterns
- **Pattern Matching** (1 position): ~1-5μs
- **Pattern Matching** (5 positions): ~10-50μs
- **Prediction**: ~100-500μs depending on matched patterns

## API Endpoints

### POST `/api/predict`

Get predictions for partial vault pattern.

**Request:**
```json
{
  "revealed": {
    "0": 1,
    "1": 2,
    "5": 3
  },
  "alpha": 0.75
}
```

**Response:**
```json
{
  "recommendations": [
    {
      "position": 2,
      "prob_diamond": 0.45,
      "prob_cash": 0.35,
      "prob_silver": 0.20,
      "score": 0.30
    },
    ...
  ],
  "matched_patterns": 1234,
  "total_frequency": 5678
}
```

### POST `/api/update`

Update pattern frequency after a complete game.

**Request:**
```json
{
  "pattern": [1, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3]
}
```

**Response:**
```json
{
  "status": "success"
}
```

### GET `/api/stats`

Get service statistics.

**Response:**
```json
{
  "total_patterns": 27720,
  "total_frequency": 12345
}
```

### GET `/health`

Health check endpoint.

**Response:**
```json
{
  "status": "healthy"
}
```

## Usage

### Build and Run

```bash
# Build
go build -o hesit-service

# Run
./hesit-service -port 8080 -data-dir ./data

# Or with go run
go run main.go -port 8080 -data-dir ./data
```

### Example cURL Requests

```bash
# Predict
curl -X POST http://localhost:8080/api/predict \
  -H "Content-Type: application/json" \
  -d '{"revealed": {"0": 1, "1": 2}, "alpha": 0.75}'

# Update
curl -X POST http://localhost:8080/api/update \
  -H "Content-Type: application/json" \
  -d '{"pattern": [1,1,1,1,1,2,2,2,2,3,3,3]}'

# Stats
curl http://localhost:8080/api/stats
```

## Testing

### Run All Tests

```bash
go test ./...
```

### Run Tests with Coverage

```bash
go test -cover ./...
```

### Run Benchmarks

```bash
go test -bench=. -benchmem ./...
```

### Test Coverage

The test suite covers:
- ✅ Pattern generation uniqueness and correctness
- ✅ Pattern matching logic
- ✅ Bayesian probability computation
- ✅ Recommendation ranking
- ✅ Frequency updates
- ✅ Index performance
- ✅ API error handling

## Data Storage

Patterns are stored in binary format:
- `patterns.bin`: Pattern positions (12 bytes per pattern)
- `frequencies.bin`: Pattern frequencies (8 bytes per pattern)

Total size: ~277KB for 27,720 patterns.

## Complexity Analysis

### Time Complexity

| Operation | Complexity | Notes |
|-----------|-----------|-------|
| Pattern Generation | O(n) | n = 27,720 |
| Index Creation | O(n) | One-time at startup |
| Pattern Matching | O(k * m) | k = revealed positions, m = avg matches |
| Prediction | O(m * 12) | m = matched patterns |
| Frequency Update | O(1) | Direct index access |

### Space Complexity

| Component | Size | Notes |
|-----------|------|-------|
| Patterns | ~277KB | 27,720 patterns |
| Index | ~1.3MB | 12 positions × 3 values × indices |
| Total RAM | ~2MB | Excluding Go runtime |

## Design Decisions

### Why File Storage?

- **Simplicity**: No external dependencies
- **Performance**: Binary format is fast to read/write
- **Portability**: Works anywhere filesystem exists
- **Trade-off**: Not suitable for distributed systems (use DB for that)

### Why Indexing?

- **Performance**: O(k) matching vs O(n) brute force
- **Memory**: Acceptable overhead (~1.3MB)
- **Trade-off**: Index must be rebuilt if patterns change (rare)

### Why Bayesian Approach?

- **Theoretical Foundation**: Well-established probability theory
- **Adaptive**: Learns from frequency updates
- **Interpretable**: Probabilities have clear meaning
- **Trade-off**: Assumes patterns are independent (reasonable for this use case)