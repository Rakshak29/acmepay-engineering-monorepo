"""
Real-time risk scoring engine evaluating payment transaction fraud risk.
"""

from typing import Dict, Any

class RiskEvaluator:
    def __init__(self, threshold: float = 0.75):
        self.threshold = threshold

    def evaluate_risk(self, transaction: Dict[str, Any]) -> Dict[str, Any]:
        """
        Calculates a risk score between 0.0 (safe) and 1.0 (fraudulent).
        """
        amount = transaction.get("amount_cents", 0)
        currency = transaction.get("currency", "USD")
        
        base_score = 0.1
        if amount > 100000:  # > $1,000
            base_score += 0.3
        if currency not in ["USD", "EUR", "GBP"]:
            base_score += 0.2

        is_fraud = base_score >= self.threshold
        return {
            "transaction_id": transaction.get("id"),
            "risk_score": round(base_score, 2),
            "action": "BLOCK" if is_fraud else "APPROVE",
            "is_fraud": is_fraud
        }

# rev: 51 2023-07-09T16:23:00Z

# rev: 132 2024-05-28T10:41:00Z

# rev: 172 2024-12-02T13:57:00Z
