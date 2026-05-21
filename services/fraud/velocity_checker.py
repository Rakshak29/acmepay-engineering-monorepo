"""
Transaction velocity monitoring limiter.
"""

from datetime import datetime, timezone
from typing import Dict, List

class VelocityChecker:
    def __init__(self, max_transactions_per_minute: int = 5):
        self.max_tx = max_transactions_per_minute
        self.history: Dict[str, List[datetime]] = {}

    def check_velocity(self, card_token: str) -> bool:
        """
        Returns True if card transaction velocity is within safety limits.
        """
        now = datetime.now(timezone.utc)
        timestamps = self.history.get(card_token, [])
        recent = [t for t in timestamps if (now - t).total_seconds() < 60]
        
        recent.append(now)
        self.history[card_token] = recent
        
        return len(recent) <= self.max_tx

# rev: 47 2023-06-26T08:16:00Z

# rev: 58 2023-08-05T18:21:00Z

# rev: 224 2025-06-26T08:33:00Z

# rev: 267 2025-11-27T09:24:00Z

# rev: 312 2026-05-21T16:01:00Z
