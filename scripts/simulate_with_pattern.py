#!/usr/bin/env python3
"""
Simulate game with a specific pattern
Uses actual pattern for revealing, enabling more accurate testing
"""

import json
import sys
import urllib.request
from typing import Dict, Optional, List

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


class PatternSimulator:
    def __init__(self, api_url: str = API_URL, alpha: float = ALPHA):
        self.api_url = api_url
        self.alpha = alpha
        self.revealed: Dict[int, int] = {}
        self.target_pattern: Optional[List[int]] = None
        
    def check_service(self) -> bool:
        """Check if service is running"""
        try:
            req = urllib.request.Request(f"{self.api_url}/health")
            with urllib.request.urlopen(req, timeout=2) as response:
                return response.getcode() == 200
        except:
            return False
    
    def set_target_pattern(self, pattern: List[int]):
        """Set the target pattern to simulate against"""
        if len(pattern) != 12:
            raise ValueError("Pattern must have 12 positions")
        self.target_pattern = pattern
        print(f"{BLUE}Target pattern set: {pattern}{NC}")
    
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
    
    def reveal_position(self, position: int) -> int:
        """Reveal position from target pattern"""
        if not self.target_pattern:
            raise ValueError("Target pattern not set")
        return self.target_pattern[position]
    
    def update_pattern(self) -> bool:
        """Update pattern frequency after game ends"""
        if not self.target_pattern:
            return False
            
        try:
            payload = {"pattern": self.target_pattern}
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
    
    def run(self, stop_on_diamond: bool = True):
        """Main game loop"""
        print(f"{BLUE}=== Monopoly Go Bank Heist Simulator (with Pattern) ==={NC}")
        print(f"API URL: {self.api_url}")
        print(f"Alpha: {self.alpha}")
        print()
        
        if not self.target_pattern:
            print(f"{RED}Error: Target pattern not set{NC}")
            return 1
        
        # Check service
        if not self.check_service():
            print(f"{RED}Error: Service is not running at {self.api_url}{NC}")
            print("Please start the service first: ./hesit-service")
            return 1
        
        step = 1
        found_diamond = False
        
        while len(self.revealed) < 12 and (not stop_on_diamond or not found_diamond):
            print(f"{YELLOW}--- Step {step} ---{NC}")
            
            # Get predictions
            print("Getting predictions...")
            predictions = self.predict()
            
            if not predictions:
                print(f"{RED}Error: Failed to get predictions{NC}")
                break
            
            # Display info
            matched = predictions.get('matched_patterns', 0)
            total_freq = predictions.get('total_frequency', 0)
            print(f"Matched patterns: {matched}, Total frequency: {total_freq}")
            
            recommendations = predictions.get('recommendations', [])
            if not recommendations:
                print(f"{RED}No recommendations available{NC}")
                break
            
            # Show top 3 recommendations
            print("Top recommendations:")
            for i, rec in enumerate(recommendations[:3]):
                pos = rec['position']
                prob_d = rec['prob_diamond']
                prob_c = rec['prob_cash']
                prob_s = rec['prob_silver']
                score = rec['score']
                print(f"  Position {pos}: Diamond={prob_d:.2%}, Cash={prob_c:.2%}, "
                      f"Silver={prob_s:.2%}, Score={score:.4f}")
            
            # Choose best position (highest score)
            best_rec = recommendations[0]
            best_pos = best_rec['position']
            
            # Reveal position from target pattern
            print(f"{GREEN}Revealing position {best_pos}...{NC}")
            revealed_value = self.reveal_position(best_pos)
            self.revealed[best_pos] = revealed_value
            
            # Check result
            if revealed_value == DIAMOND:
                print(f"{GREEN}✓ Found DIAMOND at position {best_pos}!{NC}")
                found_diamond = True
                if stop_on_diamond:
                    break
            elif revealed_value == CASH:
                print(f"{YELLOW}○ Found CASH at position {best_pos}{NC}")
            else:
                print(f"{RED}○ Found SILVER at position {best_pos}{NC}")
            
            print()
            step += 1
            
            # Safety limit
            if step > 20:
                print(f"{RED}Safety limit reached{NC}")
                break
        
        # Game ended
        print(f"{BLUE}=== Game Ended ==={NC}")
        print("Revealed positions:")
        for pos in range(12):
            if pos in self.revealed:
                value = self.revealed[pos]
                print(f"  Position {pos}: {self.get_value_name(value)}")
            else:
                print(f"  Position {pos}: Not revealed")
        
        # Update pattern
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
    
    parser = argparse.ArgumentParser(
        description='Simulate Monopoly Go Bank Heist game with a specific pattern'
    )
    parser.add_argument('--api-url', default=API_URL, 
                       help='API URL (default: http://localhost:8080)')
    parser.add_argument('--alpha', type=float, default=ALPHA, 
                       help=f'Alpha parameter (default: {ALPHA})')
    parser.add_argument('--pattern', type=str, required=True,
                       help='Pattern as JSON array, e.g., "[1,1,1,1,1,2,2,2,2,3,3,3]"')
    parser.add_argument('--continue-after-diamond', action='store_true',
                       help='Continue revealing even after finding diamond')
    
    args = parser.parse_args()
    
    # Parse pattern
    try:
        pattern = json.loads(args.pattern)
        if not isinstance(pattern, list) or len(pattern) != 12:
            raise ValueError("Pattern must be a list of 12 integers")
    except json.JSONDecodeError:
        print(f"{RED}Error: Invalid JSON pattern{NC}")
        return 1
    except ValueError as e:
        print(f"{RED}Error: {e}{NC}")
        return 1
    
    simulator = PatternSimulator(api_url=args.api_url, alpha=args.alpha)
    simulator.set_target_pattern(pattern)
    
    return simulator.run(stop_on_diamond=not args.continue_after_diamond)


if __name__ == '__main__':
    sys.exit(main())
