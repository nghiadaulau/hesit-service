#!/usr/bin/env python3
"""
Simulate Monopoly Go Bank Heist game
From selecting the first position until finding a Diamond
"""

import json
import random
import sys
import urllib.request
import urllib.parse
from typing import Dict, Optional

API_URL = "http://localhost:8080"
ALPHA = 0.75

GREEN = '\033[0;32m'
YELLOW = '\033[1;33m'
RED = '\033[0;31m'
BLUE = '\033[0;34m'
NC = '\033[0m'

DIAMOND = 1
CASH = 2
SILVER = 3


class GameSimulator:
    def __init__(self, api_url: str = API_URL, alpha: float = ALPHA):
        self.api_url = api_url
        self.alpha = alpha
        self.revealed: Dict[int, int] = {}
        
    def check_service(self) -> bool:
        """Check if service is running"""
        try:
            req = urllib.request.Request(f"{self.api_url}/health")
            with urllib.request.urlopen(req, timeout=2) as response:
                return response.getcode() == 200
        except:
            return False
    
    def predict(self) -> Optional[dict]:
        """Call predict API"""
        try:
            payload = {
                "revealed": self.revealed,
                "alpha": self.alpha
            }
            data = json.dumps(payload).encode('utf-8')
            req = urllib.request.Request(
                f"{self.api_url}/api/predict",
                data=data,
                headers={'Content-Type': 'application/json'},
                method='POST'
            )
            with urllib.request.urlopen(req, timeout=5) as response:
                return json.loads(response.read().decode('utf-8'))
        except Exception as e:
            print(f"{RED}Error calling predict API: {e}{NC}")
            return None
    
    def reveal_position(self, position: int, predictions: dict) -> int:
        """
        Simulate revealing a position based on probabilities
        In real game, this would be the actual revealed value
        """
        prob_diamond = 0.0
        prob_cash = 0.0
        prob_silver = 0.0
        
        for rec in predictions.get('recommendations', []):
            if rec['position'] == position:
                prob_diamond = rec['prob_diamond']
                prob_cash = rec['prob_cash']
                prob_silver = rec['prob_silver']
                break
        
        rand = random.random()
        
        if rand < prob_diamond:
            return DIAMOND
        elif rand < prob_diamond + prob_cash:
            return CASH
        else:
            return SILVER
    
    def update_pattern(self) -> bool:
        """Update pattern frequency after game ends"""
        if len(self.revealed) < 12:
            print(f"{YELLOW}Note: Cannot update pattern - not all positions revealed{NC}")
            return False
        pattern = [0] * 12
        for pos, val in self.revealed.items():
            pattern[pos] = val
        
        try:
            payload = {"pattern": pattern}
            data = json.dumps(payload).encode('utf-8')
            req = urllib.request.Request(
                f"{self.api_url}/api/update",
                data=data,
                headers={'Content-Type': 'application/json'},
                method='POST'
            )
            with urllib.request.urlopen(req, timeout=5) as response:
                return response.getcode() == 200
        except Exception as e:
            print(f"{RED}Error updating pattern: {e}{NC}")
            return False
    
    def get_value_name(self, value: int) -> str:
        """Get human-readable name for value"""
        names = {
            DIAMOND: f"{GREEN}DIAMOND{NC}",
            CASH: f"{YELLOW}CASH{NC}",
            SILVER: f"{RED}SILVER{NC}"
        }
        return names.get(value, "UNKNOWN")
    
    def run(self):
        """Main game loop"""
        print(f"{BLUE}=== Monopoly Go Bank Heist Simulator ==={NC}")
        print(f"API URL: {self.api_url}")
        print(f"Alpha: {self.alpha}")
        print()
        if not self.check_service():
            print(f"{RED}Error: Service is not running at {self.api_url}{NC}")
            print("Please start the service first: ./hesit-service")
            sys.exit(1)
        
        step = 1
        found_diamond = False
        
        while len(self.revealed) < 12 and not found_diamond:
            print(f"{YELLOW}--- Step {step} ---{NC}")
            print("Getting predictions...")
            predictions = self.predict()
            
            if not predictions:
                print(f"{RED}Error: Failed to get predictions{NC}")
                break
            
            matched = predictions.get('matched_patterns', 0)
            total_freq = predictions.get('total_frequency', 0)
            print(f"Matched patterns: {matched}, Total frequency: {total_freq}")
            
            recommendations = predictions.get('recommendations', [])
            if not recommendations:
                print(f"{RED}No recommendations available{NC}")
                break
            
            print("Top recommendations:")
            for i, rec in enumerate(recommendations[:3]):
                pos = rec['position']
                prob_d = rec['prob_diamond']
                prob_c = rec['prob_cash']
                prob_s = rec['prob_silver']
                score = rec['score']
                print(f"  Position {pos}: Diamond={prob_d:.2%}, Cash={prob_c:.2%}, "
                      f"Silver={prob_s:.2%}, Score={score:.4f}")
            
            best_rec = recommendations[0]
            best_pos = best_rec['position']
            
            print(f"{GREEN}Revealing position {best_pos}...{NC}")
            revealed_value = self.reveal_position(best_pos, predictions)
            self.revealed[best_pos] = revealed_value
            
            if revealed_value == DIAMOND:
                print(f"{GREEN}✓ Found DIAMOND at position {best_pos}!{NC}")
                found_diamond = True
            elif revealed_value == CASH:
                print(f"{YELLOW}○ Found CASH at position {best_pos}{NC}")
            else:
                print(f"{RED}○ Found SILVER at position {best_pos}{NC}")
            
            print()
            step += 1
            
            if step > 20:
                print(f"{RED}Safety limit reached{NC}")
                break
        
        print(f"{BLUE}=== Game Ended ==={NC}")
        print("Revealed positions:")
        for pos in range(12):
            if pos in self.revealed:
                value = self.revealed[pos]
                print(f"  Position {pos}: {self.get_value_name(value)}")
            else:
                print(f"  Position {pos}: Not revealed")
        
        if len(self.revealed) == 12:
            print()
            print("Updating pattern frequency...")
            if self.update_pattern():
                print(f"{GREEN}✓ Pattern updated successfully{NC}")
            else:
                print(f"{RED}✗ Failed to update pattern{NC}")
        
        if found_diamond:
            print(f"{GREEN}✓ Successfully found Diamond!{NC}")
            return 0
        else:
            print(f"{YELLOW}Did not find Diamond in this game{NC}")
            return 1


def main():
    import argparse
    
    parser = argparse.ArgumentParser(description='Simulate Monopoly Go Bank Heist game')
    parser.add_argument('--api-url', default=API_URL, help='API URL (default: http://localhost:8080)')
    parser.add_argument('--alpha', type=float, default=ALPHA, help=f'Alpha parameter (default: {ALPHA})')
    
    args = parser.parse_args()
    
    simulator = GameSimulator(api_url=args.api_url, alpha=args.alpha)
    sys.exit(simulator.run())


if __name__ == '__main__':
    main()
