# Game Simulation Scripts

Scripts to simulate Monopoly Go Bank Heist game from start to finish.

## Scripts

### 1. `simulate_game.py` - Simulation with probabilities

This script simulates the game by:
- Calling predict API to get recommendations
- Selecting position with highest score
- Revealing position based on probabilities (random but weighted)
- Continuing until Diamond is found or all positions are revealed

**Usage:**
```bash
# Start service first
./hesit-service -port 8080 -data-dir ./data &

# Run simulation
python3 scripts/simulate_game.py

# With custom API URL and alpha
python3 scripts/simulate_game.py --api-url http://localhost:8080 --alpha 0.8
```

### 2. `simulate_with_pattern.py` - Simulation with specific pattern

This script simulates with a specific pattern (from database):
- Set target pattern first
- Reveal positions from target pattern (not random)
- Enables more accurate testing

**Usage:**
```bash
# With specific pattern
python3 scripts/simulate_with_pattern.py --pattern "[1,1,1,1,1,2,2,2,2,3,3,3]"

# Continue revealing after finding Diamond
python3 scripts/simulate_with_pattern.py \
  --pattern "[1,1,1,1,1,2,2,2,2,3,3,3]" \
  --continue-after-diamond
```

### 3. `simulate_game.sh` - Bash version

Bash script similar to Python version but requires dependencies:
- `python3` (for JSON parsing)
- `bc` (for floating point comparison)
- `curl`

**Usage:**
```bash
./scripts/simulate_game.sh

# With environment variables
API_URL=http://localhost:8080 ALPHA=0.8 ./scripts/simulate_game.sh
```

## Example Workflow

### Test with specific pattern:

```bash
# 1. Start service
./hesit-service -port 8080 -data-dir ./data &

# 2. Run simulation with pattern having Diamond at position 5
python3 scripts/simulate_with_pattern.py \
  --pattern "[1,1,1,1,1,1,2,2,2,2,3,3]" \
  --alpha 0.75

# Output will show:
# - Step 1: Predict → Recommend position X
# - Reveal position X → Found CASH/SILVER
# - Step 2: Predict with revealed positions → Recommend position Y
# - Reveal position Y → Found DIAMOND!
# - Update pattern frequency
```

### Test with probabilities:

```bash
# Run simulation with random reveal (based on probabilities)
python3 scripts/simulate_game.py --alpha 0.75
```

## Notes

- **Pattern format**: JSON array with 12 integers (1=Diamond, 2=Cash, 3=Silver)
- **Alpha parameter**: 0.5-1.0, higher value means larger penalty for Silver
- **Update pattern**: Only updates when complete pattern is available (12 positions)
- **Stop condition**: Stops when Diamond is found (or all positions revealed)

## Dependencies

### Python scripts:
- Only requires Python 3 (uses built-in urllib, no additional installation needed)

### Bash script:
- `python3`
- `bc` (calculator)
- `curl`
