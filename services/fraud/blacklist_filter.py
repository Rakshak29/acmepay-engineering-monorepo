"""
Blacklist filtering for suspicious IP addresses and card tokens.
"""

from typing import Set

class BlacklistFilter:
    def __init__(self):
        self.blacklisted_ips: Set[str] = {"192.0.2.1", "198.51.100.42"}
        self.blacklisted_cards: Set[str] = {"tok_fraudulent_card_99"}

    def is_blacklisted(self, ip_address: str, card_token: str) -> bool:
        return ip_address in self.blacklisted_ips or card_token in self.blacklisted_cards

# rev: 1 2023-01-18T17:22:00Z

# rev: 119 2024-04-07T10:51:00Z

# rev: 136 2024-06-04T18:17:00Z

# rev: 182 2024-12-30T08:26:00Z

# rev: 183 2025-01-05T16:21:00Z

# rev: 227 2025-07-08T18:13:00Z

# rev: 299 2026-04-07T11:45:00Z
