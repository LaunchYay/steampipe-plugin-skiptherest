"""Runs every postgres example of docs/ with Steampipe against the live API, and stops with 1 when one fails."""
import json
import pathlib
import re
import subprocess
import sys

root = pathlib.Path(__file__).resolve().parent.parent
failed = 0
for page in sorted(root.glob("docs/**/*.md")):
    for number, sql in enumerate(re.findall(r"```sql(?:\+postgres)?\n(.*?)```", page.read_text(), re.S), 1):
        run = subprocess.run(
            ["steampipe", "query", "--output", "json", sql], capture_output=True, text=True, timeout=600
        )
        try:
            rows = json.loads(run.stdout)["rows"]
        except (ValueError, KeyError):
            rows = None
        if run.returncode or rows is None:
            failed += 1
            print(f"FAILED {page.name} {number}: {(run.stderr or run.stdout).strip()[:600]}")
        else:
            first = json.dumps(rows[0])[:300] if rows else "-"
            print(f"ok {page.name} {number}: {len(rows)} rows, first {first}")
sys.exit(1 if failed else 0)
