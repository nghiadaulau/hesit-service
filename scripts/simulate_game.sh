#!/bin/bash

# Simulate Monopoly Go Bank Heist game
# From selecting the first position until finding a Diamond

API_URL="${API_URL:-http://localhost:8080}"
ALPHA="${ALPHA:-0.75}"

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Revealed positions: map[position]=value
declare -A revealed

# Function to call predict API
predict() {
    local revealed_json="{"
    local first=true
    
    for pos in "${!revealed[@]}"; do
        if [ "$first" = true ]; then
            first=false
        else
            revealed_json+=","
        fi
        revealed_json+="\"$pos\":${revealed[$pos]}"
    done
    
    revealed_json+="}"
    
    local request_json="{\"revealed\":$revealed_json,\"alpha\":$ALPHA}"
    
    curl -s -X POST "$API_URL/api/predict" \
        -H "Content-Type: application/json" \
        -d "$request_json"
}

# Function to get best position from recommendations
get_best_position() {
    local response="$1"
    
    # Extract first recommendation position (highest score)
    echo "$response" | python3 -c "
import sys, json
try:
    data = json.load(sys.stdin)
    if data.get('recommendations') and len(data['recommendations']) > 0:
        print(data['recommendations'][0]['position'])
    else:
        print(-1)
except:
    print(-1)
"
}

# Function to reveal a position (simulate game reveal)
reveal_position() {
    local pos=$1
    
    # In real game, this would be the actual revealed value
    # For simulation, we'll use a pattern from the matched patterns
    # For now, let's simulate: randomly pick from probabilities
    
    local response=$(predict)
    local prob_diamond=$(echo "$response" | python3 -c "
import sys, json
try:
    data = json.load(sys.stdin)
    for rec in data.get('recommendations', []):
        if rec['position'] == $pos:
            print(rec['prob_diamond'])
            break
except:
    print(0)
")
    
    # Simulate reveal based on probability
    # Higher prob_diamond = more likely to be diamond
    local rand=$(python3 -c "import random; print(random.random())")
    
    if (( $(echo "$rand < $prob_diamond" | bc -l) )); then
        echo 1  # Diamond
    elif (( $(echo "$rand < $prob_diamond + 0.33" | bc -l) )); then
        echo 2  # Cash
    else
        echo 3  # Silver
    fi
}

# Function to update pattern after game ends
update_pattern() {
    local pattern_json="["
    for i in {0..11}; do
        if [ $i -gt 0 ]; then
            pattern_json+=","
        fi
        pattern_json+="${revealed[$i]:-0}"
    done
    pattern_json+="]"
    
    local request_json="{\"pattern\":$pattern_json}"
    
    curl -s -X POST "$API_URL/api/update" \
        -H "Content-Type: application/json" \
        -d "$request_json"
}

# Main game loop
echo -e "${BLUE}=== Monopoly Go Bank Heist Simulator ===${NC}"
echo "API URL: $API_URL"
echo "Alpha: $ALPHA"
echo ""

# Check if service is running
if ! curl -s "$API_URL/health" > /dev/null 2>&1; then
    echo -e "${RED}Error: Service is not running at $API_URL${NC}"
    echo "Please start the service first: ./hesit-service"
    exit 1
fi

step=1
found_diamond=false

while [ ${#revealed[@]} -lt 12 ] && [ "$found_diamond" = false ]; do
    echo -e "${YELLOW}--- Step $step ---${NC}"
    
    # Get predictions
    echo "Getting predictions..."
    response=$(predict)
    
    if [ -z "$response" ] || [ "$response" = "null" ]; then
        echo -e "${RED}Error: Failed to get predictions${NC}"
        break
    fi
    
    # Display matched patterns info
    matched=$(echo "$response" | python3 -c "import sys, json; data=json.load(sys.stdin); print(data.get('matched_patterns', 0))")
    total_freq=$(echo "$response" | python3 -c "import sys, json; data=json.load(sys.stdin); print(data.get('total_frequency', 0))")
    echo "Matched patterns: $matched, Total frequency: $total_freq"
    
    # Get best position
    best_pos=$(get_best_position "$response")
    
    if [ "$best_pos" = "-1" ]; then
        echo -e "${RED}No recommendations available${NC}"
        break
    fi
    
    # Show top 3 recommendations
    echo "Top recommendations:"
    echo "$response" | python3 -c "
import sys, json
data = json.load(sys.stdin)
for i, rec in enumerate(data.get('recommendations', [])[:3]):
    pos = rec['position']
    prob_d = rec['prob_diamond']
    prob_c = rec['prob_cash']
    prob_s = rec['prob_silver']
    score = rec['score']
    print(f\"  Position {pos}: Diamond={prob_d:.2%}, Cash={prob_c:.2%}, Silver={prob_s:.2%}, Score={score:.4f}\")
"
    
    # Reveal the best position
    echo -e "${GREEN}Revealing position $best_pos...${NC}"
    revealed_value=$(reveal_position "$best_pos")
    revealed[$best_pos]=$revealed_value
    
    case $revealed_value in
        1)
            echo -e "${GREEN}✓ Found DIAMOND at position $best_pos!${NC}"
            found_diamond=true
            ;;
        2)
            echo -e "${YELLOW}○ Found CASH at position $best_pos${NC}"
            ;;
        3)
            echo -e "${RED}○ Found SILVER at position $best_pos${NC}"
            ;;
    esac
    
    echo ""
    step=$((step + 1))
    
    # Safety limit
    if [ $step -gt 20 ]; then
        echo -e "${RED}Safety limit reached${NC}"
        break
    fi
done

# Game ended
echo -e "${BLUE}=== Game Ended ===${NC}"
echo "Revealed positions:"
for pos in {0..11}; do
    if [ -n "${revealed[$pos]}" ]; then
        case ${revealed[$pos]} in
            1) echo -e "  Position $pos: ${GREEN}DIAMOND${NC}" ;;
            2) echo -e "  Position $pos: ${YELLOW}CASH${NC}" ;;
            3) echo -e "  Position $pos: ${RED}SILVER${NC}" ;;
        esac
    else
        echo "  Position $pos: Not revealed"
    fi
done

# Update pattern if we have at least some positions revealed
if [ ${#revealed[@]} -gt 0 ]; then
    echo ""
    echo "Updating pattern frequency..."
    update_response=$(update_pattern)
    echo "$update_response"
fi

if [ "$found_diamond" = true ]; then
    echo -e "${GREEN}✓ Successfully found Diamond!${NC}"
    exit 0
else
    echo -e "${YELLOW}Did not find Diamond in this game${NC}"
    exit 1
fi
