#!/usr/bin/env python3
import re, urllib.request
url = "https://djfunds-static.imedao.com/static/js/manifest.cc1d3947.js"
req = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"})
text = urllib.request.urlopen(req, timeout=30).read().decode()
# webpack manifest pattern
chunks = dict(re.findall(r'"(\d+)":"([a-f0-9]+)"', text))
print("308 hash:", chunks.get("308"))
for k in sorted(chunks, key=int):
    if k in {"308", "309", "310", "0", "2", "4", "5"}:
        print(k, chunks[k])

