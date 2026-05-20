"""
Machine Learning inference rules for fraud probability estimation.
"""

from typing import Dict

def compute_fraud_probability(features: Dict[str, float]) -> float:
    """
    Simulates ML model inference score based on transaction features.
    """
    card_age = features.get("card_age_days", 30)
    device_trust = features.get("device_trust_score", 0.8)
    
    risk = 0.0
    if card_age < 7:
        risk += 0.4
    if device_trust < 0.5:
        risk += 0.35
        
    return min(1.0, risk)

# rev: 20 2023-04-14T11:56:00Z

# rev: 36 2023-06-02T13:15:00Z

# rev: 50 2023-07-07T12:32:00Z

# rev: 153 2024-07-30T15:04:00Z

# rev: 221 2025-06-13T17:38:00Z

# rev: 311 2026-05-20T14:22:00Z
