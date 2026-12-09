#!/usr/bin/env python3
import re
from pathlib import Path

t = Path("/tmp/djapp.js").read_text(errors="ignore")
apis = sorted(set(re.findall(r"djapi/[a-zA-Z0-9_/-]+", t)))
print("\n".join(apis))
for kw in ["pe_pb", "percentile", "year_cnt", "10年", "history", "index_eva"]:
    print("\n---", kw, "---")
    for m in re.finditer(kw, t):
        start = max(0, m.start() - 60)
        print(t[start : m.start() + 80].replace("\n", " ")[:160])
        break

