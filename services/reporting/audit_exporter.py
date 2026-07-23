"""
CSV Exporter for merchant audit logs.
"""

import csv
import io
from typing import List, Dict, Any

class AuditExporter:
    def export_to_csv(self, records: List[Dict[str, Any]]) -> str:
        output = io.StringIO()
        if not records:
            return ""
        
        writer = csv.DictWriter(output, fieldnames=records[0].keys())
        writer.writeheader()
        writer.writerows(records)
        return output.getvalue()

# rev: 22 2023-04-17T14:03:00Z

# rev: 150 2024-07-26T10:16:00Z

# rev: 151 2024-07-26T14:31:00Z

# rev: 156 2024-08-06T14:16:00Z

# rev: 168 2024-10-13T09:37:00Z

# rev: 170 2024-11-16T17:20:00Z

# rev: 186 2025-01-31T10:05:00Z

# rev: 300 2026-04-12T13:12:00Z

# rev: 317 2026-06-19T09:08:00Z

# rev: 325 2026-07-23T18:02:00Z
