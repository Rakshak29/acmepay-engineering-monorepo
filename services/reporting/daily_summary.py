"""
Aggregates daily transaction metrics and payout summaries.
"""

from typing import List, Dict, Any

def compute_daily_summary(daily_transactions: List[Dict[str, Any]]) -> Dict[str, Any]:
    succeeded = [t for t in daily_transactions if t.get("status") == "SUCCEEDED"]
    failed = [t for t in daily_transactions if t.get("status") == "FAILED"]
    
    return {
        "total_processed": len(daily_transactions),
        "succeeded_count": len(succeeded),
        "failed_count": len(failed),
        "success_rate": len(succeeded) / max(1, len(daily_transactions))
    }

# rev: 78 2023-09-30T15:42:00Z

# rev: 135 2024-06-04T11:53:00Z

# rev: 252 2025-09-11T16:29:00Z

# rev: 296 2026-03-31T13:36:00Z
